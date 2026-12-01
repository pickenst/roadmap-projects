/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	ts "github.com/pickenst/roadmap-projects/tree/main/Go/task-cli/internal/task_store"
	"github.com/spf13/cobra"
	"strconv"
)

// markCmd represents the mark command
var markInProgressCmd = &cobra.Command{
	Use:     "mark-in-progress <id>",
	Short:   "Mark a task as in progress",
	Long:    `Mark the task with the provided numeric ID as in progress in tasks.json.`,
	Example: "  task-tracker mark-in-progress 1",
	Run: func(cmd *cobra.Command, args []string) {
		var store ts.TaskStore = ts.TaskStore{Dir: ".", FileName: "tasks.json"}
		if len(args) < 1 {
			fmt.Println("No task ID given")
		} else {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				fmt.Println("Please enter a valid integer ID")
				return
			}
			store.SetStatus(id, ts.TaskInProgress)
		}
	},
}

var markDoneCmd = &cobra.Command{
	Use:     "mark-done <id>",
	Short:   "Mark a task as done",
	Long:    `Mark the task with the provided numeric ID as done in tasks.json.`,
	Example: "  task-tracker mark-done 1",
	Run: func(cmd *cobra.Command, args []string) {
		var store ts.TaskStore = ts.TaskStore{Dir: ".", FileName: "tasks.json"}
		if len(args) < 1 {
			fmt.Println("No task ID given")
		} else {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				fmt.Println("Please enter a valid integer ID")
				return
			}
			store.SetStatus(id, ts.TaskDone)
		}
	},
}

var markTodoCmd = &cobra.Command{
	Use:     "mark-todo <id>",
	Short:   "Mark a task as todo",
	Long:    `Mark the task with the provided numeric ID as todo in tasks.json.`,
	Example: "  task-tracker mark-todo 1",
	Run: func(cmd *cobra.Command, args []string) {
		var store ts.TaskStore = ts.TaskStore{Dir: ".", FileName: "tasks.json"}
		if len(args) < 1 {
			fmt.Println("No task ID given")
		} else {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				fmt.Println("Please enter a valid integer ID")
				return
			}
			store.SetStatus(id, ts.TaskPending)
		}
	},
}

func init() {
	rootCmd.AddCommand(markInProgressCmd)
	rootCmd.AddCommand(markDoneCmd)
	rootCmd.AddCommand(markTodoCmd)
	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// markCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// markCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
