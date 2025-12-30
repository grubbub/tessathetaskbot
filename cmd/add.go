package cmd

import (
	"fmt"
	"time"

	"tessathetaskbot/internal/tasks"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [task title]",
	Short: "Add a new task",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		title := args[0]

		list, err := tasks.LoadTasks()
		if err != nil {
			return err
		}

		task := tasks.Task{
			ID:        len(list) + 1,
			Title:     title,
			Status:    "pending",
			CreatedAt: time.Now(),
		}

		list = append(list, task)

		if err := tasks.SaveTasks(list); err != nil {
			return err
		}

		fmt.Printf("Added task #%d: %s\n", task.ID, task.Title)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
