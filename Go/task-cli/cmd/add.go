/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"log"

	ts "github.com/pickenst/roadmap-projects/tree/main/Go/task-cli/internal/task_store"
	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:     "add <description>",
	Short:   "Add a new task",
	Long:    `Add a new task with the provided description and store it in tasks.json.`,
	Example: "  task-tracker add \"Buy groceries\"",
	Run: func(cmd *cobra.Command, args []string) {
		var store ts.TaskStore = ts.TaskStore{".", "tasks.json"}
		if len(args) > 1 {
			fmt.Println("Be sure to surround add arguments with spaces in parentheses (\"\")")
		} else if len(args) < 1 {
			fmt.Println("No arguments given")
		} else {
			id, err := store.Add(args[0])
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("Task added successfully (ID: %d)", id)
		}
	},
}

func init() {
	rootCmd.AddCommand(addCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// addCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// addCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
