package cli

import (
	"errors"
	"fmt"
	"os"

	"nexus-orchestrator/internal/adapters/outbound/dbbackup"
	"nexus-orchestrator/internal/bootstrap"

	"github.com/spf13/cobra"
)

// dbPath is the database the db commands act on: the --db flag, else NEXUS_DB_PATH, else the daemon's default.
func dbPath(flag string) string {
	if flag != "" {
		return flag
	}
	if env := os.Getenv("NEXUS_DB_PATH"); env != "" {
		return env
	}
	return bootstrap.DefaultDBPath()
}

// newDBCmd returns the `nexus db` group: backup, verify and restore of the daemon's database, which holds the
// execution store and the project brain. These act on the file, not through the daemon.
func newDBCmd() *cobra.Command {
	var db string
	cmd := &cobra.Command{
		Use:   "db",
		Short: "Back up, verify and restore the daemon's database",
		Long: "The database is one SQLite file holding the task store and the project brain. backup works while the daemon runs;\n" +
			"restore needs the daemon stopped and keeps the database it replaces as <name>.pre-restore-<time>.",
	}
	cmd.PersistentFlags().StringVar(&db, "db", "", "database file (default: NEXUS_DB_PATH, else ~/.nexus/nexus.db)")

	cmd.AddCommand(&cobra.Command{
		Use:   "backup <file>",
		Short: "Write a verified, private snapshot of the database (the daemon may be running)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			info, err := dbbackup.Backup(cmd.Context(), dbPath(db), args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "backup written: %s\n  %d tasks, %d bytes, sha256 %s\n", info.Path, info.Tasks, info.Bytes, info.SHA256)
			return nil
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "verify <file>",
		Short: "Check that a file is an intact Nexus database",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			info, err := dbbackup.Verify(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "ok: %s\n  %d tasks, %d bytes, sha256 %s\n", info.Path, info.Tasks, info.Bytes, info.SHA256)
			return nil
		},
	})
	var yes bool
	restore := &cobra.Command{
		Use:   "restore <backup>",
		Short: "Replace the database with a backup (stop the daemon first)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !yes {
				return errors.New("restore replaces the database; stop the daemon and repeat with --yes")
			}
			res, err := dbbackup.Restore(cmd.Context(), args[0], dbPath(db))
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "restored %s from %s (%d tasks)\n", res.DBPath, args[0], res.Info.Tasks)
			if res.RollbackPath != "" {
				fmt.Fprintf(cmd.OutOrStdout(), "previous database kept at %s; to undo: nexus db restore %s --yes\n", res.RollbackPath, res.RollbackPath)
			}
			return nil
		},
	}
	restore.Flags().BoolVar(&yes, "yes", false, "confirm that the daemon is stopped and the database may be replaced")
	cmd.AddCommand(restore)
	return cmd
}
