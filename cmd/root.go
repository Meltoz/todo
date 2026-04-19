package cmd

import (
	"fmt"
	"os"
	"todo/internal/app"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "todo",
	Short:   "Application de gestion de todo",
	Version: "0.0.1",
	Run: func(cmd *cobra.Command, args []string) {
		listCmd.Run(cmd, []string{})
	},
}

var todoService *app.TodoService

func Execute(service *app.TodoService) {
	todoService = service
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

}
