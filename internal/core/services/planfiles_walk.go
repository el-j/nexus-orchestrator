package services

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// markdownUnder lists markdown files below a project-relative directory.
func markdownUnder(project, dir string, depth int) []string {
	var out []string
	root := filepath.Join(project, filepath.FromSlash(dir))
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if d.IsDir() {
			if rel != "." && strings.Count(filepath.ToSlash(rel), "/") >= depth {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.EqualFold(filepath.Ext(d.Name()), ".md") {
			out = append(out, path.Join(dir, filepath.ToSlash(rel)))
		}
		return nil
	})
	sort.Strings(out)
	return out
}

// discoverMarkdown walks the project for markdown files that might be plans or tasks.
func discoverMarkdown(project string) []string {
	var out []string
	visited := 0
	_ = filepath.WalkDir(project, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if visited++; visited > maxPlanWalkEntries {
			return filepath.SkipAll
		}
		rel, _ := filepath.Rel(project, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			name := d.Name()
			if rel == "." {
				return nil
			}
			hidden := strings.HasPrefix(name, ".") && name != ".claude" && name != ".nexus" && name != ".github"
			if hidden || planSkipDirs[name] || strings.Count(rel, "/") >= maxPlanWalkDepth {
				return filepath.SkipDir
			}
			return nil
		}
		low := strings.ToLower(d.Name())
		if strings.HasSuffix(low, ".md") && low != "readme.md" && low != "index.md" && low != "changelog.md" {
			out = append(out, rel)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

// readRootPlanFile reads a bounded plan file through the project root.
func readRootPlanFile(root *os.Root, name string) ([]byte, error) {
	f, err := root.Open(name)
	if err != nil {
		return nil, fmt.Errorf("planfiles: open plan: %w", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("planfiles: stat plan: %w", err)
	}
	if !info.Mode().IsRegular() || info.Size() > maxPlanFileBytes {
		return nil, fmt.Errorf("planfiles: invalid plan file")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxPlanFileBytes+1))
	if err != nil {
		return nil, fmt.Errorf("planfiles: read plan: %w", err)
	}
	if len(data) > maxPlanFileBytes {
		return nil, fmt.Errorf("planfiles: plan file too large")
	}
	return data, nil
}

// markdownUnderRoot lists markdown files using a confined project root.
func markdownUnderRoot(root *os.Root, dir string, depth int) []string {
	var out []string
	_ = fs.WalkDir(root.FS(), dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(p, dir), "/")
		if d.IsDir() {
			if rel != "" && strings.Count(rel, "/") >= depth {
				return fs.SkipDir
			}
		} else if strings.EqualFold(path.Ext(d.Name()), ".md") {
			out = append(out, p)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

// discoverMarkdownRoot finds candidate plan files using a confined project root.
func discoverMarkdownRoot(root *os.Root) []string {
	var out []string
	visited := 0
	_ = fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if visited++; visited > maxPlanWalkEntries {
			return fs.SkipAll
		}
		if d.IsDir() {
			if p == "." {
				return nil
			}
			name := d.Name()
			hidden := strings.HasPrefix(name, ".") && name != ".claude" && name != ".nexus" && name != ".github"
			if hidden || planSkipDirs[name] || strings.Count(p, "/") >= maxPlanWalkDepth {
				return fs.SkipDir
			}
			return nil
		}
		low := strings.ToLower(d.Name())
		if strings.HasSuffix(low, ".md") && low != "readme.md" && low != "index.md" && low != "changelog.md" {
			out = append(out, p)
		}
		return nil
	})
	sort.Strings(out)
	return out
}
