/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"log"
	ts "github.com/pickenst/roadmap-projects/tree/main/Go/task-cli/internal/task_store"
	cobra "github.com/spf13/cobra"
)
// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List tasks from the store",
	Long:  `Retrieve and display tasks from your JSON storage. Defaults to showing all tasks unless filtered by status.`,
	Example: `  task-tracker list
  task-tracker list --status pending
  task-tracker list -f ./work.json --json`,
	Run: func(cmd *cobra.Command, args []string) {
		var store ts.TaskStore = ts.TaskStore{Dir: ".", FileName: "tasks.json"}
		
		if len(args) > 0 {
			switch args[0] {
			case "done":
				ts.PrintTaskList(store.Done())
				break
			case "todo":
				ts.PrintTaskList(store.Pending())
				break
			case "in-progress":
				ts.PrintTaskList(store.InProgress())
				break
			case "":
				ts.PrintTaskList(store.All())
				break
			default:
				log.Fatalf("Error: Unknown argument \"%v\"", args[0])
			}
		}else{
			ts.PrintTaskList(store.All())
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
