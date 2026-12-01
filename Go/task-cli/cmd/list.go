/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	ts "github.com/pickenst/roadmap-projects/tree/main/Go/task-cli/internal/task_store"
	cobra "github.com/spf13/cobra"
	"log"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list [todo|in-progress|done]",
	Short: "List tasks",
	Long: `List tasks from tasks.json. With no status argument, all tasks are shown.
Filter the results with todo, in-progress, or done.`,
	Example: `  task-tracker list
  task-tracker list todo
  task-tracker list in-progress
  task-tracker list done`,
	Run: func(cmd *cobra.Command, args []string) {
		var store ts.TaskStore = ts.TaskStore{Dir: ".", FileName: "tasks.json"}

		if len(args) > 0 {
			switch args[0] {
			case "done":
				ts.PrintTaskList(store.GetDone())
				break
			case "todo":
				ts.PrintTaskList(store.GetPending())
				break
			case "in-progress":
				ts.PrintTaskList(store.GetInProgress())
				break
			case "":
				ts.PrintTaskList(store.GetAll())
				break
			default:
				log.Fatalf("Error: Unknown argument \"%v\"", args[0])
			}
		} else {
			ts.PrintTaskList(store.GetAll())
		}

	},
}

func init() {
	rootCmd.AddCommand(listCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// listCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// listCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
