package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/picocrawl/picocrawl/internal/storage"
)

func newRunsCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "runs", Short: "Inspect crawl runs"}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List recent runs",
		RunE: func(cmd *cobra.Command, args []string) error {
			home, _ := os.UserHomeDir()
			st, err := storage.Open(filepath.Join(home, ".picocrawl", "picocrawl.db"))
			if err != nil {
				return err
			}
			defer st.Close()
			rows, err := st.DB().QueryContext(context.Background(),
				`SELECT id, started_at, finished_at, status, done_urls, total_urls FROM runs ORDER BY started_at DESC LIMIT 50`)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var id, status string
				var startedAt, finishedAt, done, total int64
				_ = rows.Scan(&id, &startedAt, &finishedAt, &status, &done, &total)
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%d/%d\n", id, status, done, total)
			}
			return rows.Err()
		},
	})
	return cmd
}
