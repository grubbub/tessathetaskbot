package cmd

import (
	"fmt"

	"tessathetaskbot/internal/tasks"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List today's tasks",
	RunE: func(cmd *cobra.Command, args []string) error {
		list, err := tasks.LoadTasks()
		if err != nil {
			return err
		}

		if len(list) == 0 {
			fmt.Println("No tasks for today.")
			return nil
		}

		for _, t := range list {
			marker := " "
			if t.Status == "current" {
				marker = "▶"
			} else if t.Status == "done" {
				marker = "✔"
			}

			fmt.Printf("%s [%d] %s (%s)\n", marker, t.ID, t.Title, t.Status)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
