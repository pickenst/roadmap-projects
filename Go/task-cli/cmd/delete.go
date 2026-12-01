/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"strconv"

	ts "github.com/pickenst/roadmap-projects/tree/main/Go/task-cli/internal/task_store"
	"github.com/spf13/cobra"
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:     "delete <id>",
	Short:   "Delete a task",
	Long:    `Delete a task from tasks.json using its numeric task ID.`,
	Example: "  task-tracker delete 1",
	Run: func(cmd *cobra.Command, args []string) {
		store := ts.TaskStore{Dir: ".", FileName: "tasks.json"}
		if len(args) < 1 {
			fmt.Println("No task ID given")
		} else {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				fmt.Println("Please enter a valid integer ID")
				return
			}
			store.Delete(id)
		}
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// deleteCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// deleteCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
