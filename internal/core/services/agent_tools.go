package services

import (
	"context"
	"fmt"
	"nexus-orchestrator/internal/core/domain"
	"nexus-orchestrator/internal/core/ports"
	"strings"
	"time"
)

// noteWrite records a successful write for the final report and the tests-first rule.
func (a *agentRun) noteWrite(path string) {
	a.written = append(a.written, path)
	if domain.ClassifyFile(path) == domain.FileTest {
		a.wroteTest = true
	}
}

// canVerify reports whether the task has a verification command and something to run it with.
func (a *agentRun) canVerify() bool {
	return strings.TrimSpace(a.task.VerificationCommand) != "" && a.o.commandRunner != nil
}

// verify runs the verification command and reports whether it passed.
func (a *agentRun) verify(run *runHandle) (string, bool) {
	ctx, cancel := context.WithTimeout(run.ctx, 2*time.Minute)
	defer cancel()
	a.o.missionChanged(a.task.ID, func(m *domain.Mission) { m.Verify, m.VerifyAttempt = domain.VerifyRunning, m.VerifyAttempt+1 })
	out, err := a.o.commandRunner.Run(ctx, a.task.ProjectPath, a.task.VerificationCommand)
	a.task.VerificationOutput = out
	if err != nil {
		a.verifyFailed = true
		a.lastVerifyErr = out
		a.o.missionChanged(a.task.ID, func(m *domain.Mission) { m.Verify = domain.VerifyFailed })
		return fmt.Sprintf("verification FAILED (%v):\n%s", err, truncateObservation(out)), false
	}
	a.o.missionChanged(a.task.ID, func(m *domain.Mission) { m.Verify = domain.VerifyPassed })
	return "verification passed:\n" + truncateObservation(out), true
}

// persist saves the task's verification output without clobbering the log lines
// appended since the task was claimed.
func (a *agentRun) persist() {
	if cur, err := a.o.repo.GetByID(a.o.dbCtx(), a.task.ID); err == nil {
		a.task.Logs = cur.Logs
	}
	_ = a.o.repo.Update(a.o.dbCtx(), a.task)
}

// execute performs one call and returns its observation and whether the model
// finished the task successfully.
func (a *agentRun) execute(run *runHandle, c agentCall) (obs string, done bool) {
	switch c.Tool {
	case "read_file":
		return a.readFile(c.Path), false
	case "write_file":
		return a.writeFile(c), false
	case "edit_file":
		return a.edit(c), false
	case "list_dir":
		return a.listDir(c.Path), false
	case "search_files":
		return a.searchFiles(c.Query), false
	case "verify":
		if !a.canVerify() {
			return "verify: this task has no verification command", false
		}
		out, _ := a.verify(run)
		return out, false
	case "finish":
		if a.canVerify() {
			out, ok := a.verify(run)
			if !ok {
				return "cannot finish yet: " + out, false
			}
		}
		return "finished: " + c.Summary, true
	default:
		return fmt.Sprintf("unknown tool %q (use read_file, write_file, edit_file, list_dir, search_files, verify or finish)", c.Tool), false
	}
}

// readFile returns a project file for the model, or says why it cannot.
func (a *agentRun) readFile(path string) string {
	if path == "" {
		return "read_file: path is required"
	}
	text, err := a.o.fileWriter.ReadContextFiles(a.task.ProjectPath, []string{path})
	if err != nil {
		return "read_file failed: " + err.Error()
	}
	return truncateObservation(text)
}

// writeFile writes a project file for the model unless the task policy forbids it.
func (a *agentRun) writeFile(c agentCall) string {
	if c.Path == "" {
		return "write_file: path is required"
	}
	if v := policyWriteViolation(a.policy, c.Path, c.Content, a.wroteTest); v != "" {
		return v
	}
	if err := a.o.fileWriter.WriteCodeToFile(a.task.ProjectPath, c.Path, c.Content); err != nil {
		return "write_file failed: " + err.Error()
	}
	a.noteWrite(c.Path)
	return fmt.Sprintf("wrote %s (%d bytes)", c.Path, len(c.Content))
}

// listDir lists entries in relDir when the configured fileWriter supports ProjectExplorer.
func (a *agentRun) listDir(relDir string) string {
	exp, ok := a.o.fileWriter.(ports.ProjectExplorer)
	if !ok {
		return "list_dir: workspace explorer is not available"
	}
	entries, err := exp.ListDir(a.task.ProjectPath, relDir)
	if err != nil {
		return "list_dir failed: " + err.Error()
	}
	if len(entries) == 0 {
		return "(empty directory)"
	}
	return truncateObservation(strings.Join(entries, "\n"))
}

// searchFiles searches project files for query when the configured fileWriter supports ProjectExplorer.
func (a *agentRun) searchFiles(query string) string {
	if strings.TrimSpace(query) == "" {
		return "search_files: query is required"
	}
	exp, ok := a.o.fileWriter.(ports.ProjectExplorer)
	if !ok {
		return "search_files: workspace explorer is not available"
	}
	hits, err := exp.SearchFiles(a.task.ProjectPath, query)
	if err != nil {
		return "search_files failed: " + err.Error()
	}
	if len(hits) == 0 {
		return "no matches found"
	}
	return truncateObservation(strings.Join(hits, "\n"))
}

// edit replaces the single occurrence of c.Old in c.Path with c.New. Zero or
// several matches are refused so a vague edit never lands in the wrong place.
func (a *agentRun) edit(c agentCall) string {
	if c.Path == "" || c.Old == "" {
		return "edit_file: path and old are required"
	}
	text, err := a.o.fileWriter.ReadContextFiles(a.task.ProjectPath, []string{c.Path})
	if err != nil {
		return "edit_file failed: " + err.Error()
	}
	// ReadContextFiles frames the content with a header line and a trailing newline.
	if rest, ok := strings.CutPrefix(text, "// --- "+c.Path+" ---\n"); ok {
		text = strings.TrimSuffix(rest, "\n")
	}
	switch n := strings.Count(text, c.Old); {
	case n == 0:
		return "edit_file: old text not found in " + c.Path
	case n > 1:
		return fmt.Sprintf("edit_file: old text occurs %d times in %s; include more context so it is unique", n, c.Path)
	}
	updated := strings.Replace(text, c.Old, c.New, 1)
	if v := policyWriteViolation(a.policy, c.Path, updated, a.wroteTest); v != "" {
		return v
	}
	if err := a.o.fileWriter.WriteCodeToFile(a.task.ProjectPath, c.Path, updated); err != nil {
		return "edit_file failed: " + err.Error()
	}
	a.noteWrite(c.Path)
	return fmt.Sprintf("edited %s (%d bytes)", c.Path, len(updated))
}
