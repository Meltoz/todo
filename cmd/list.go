package cmd

import (
	"fmt"
	"todo/internal/domain"

	"github.com/spf13/cobra"
)

var showAll bool

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Liste les taches en cours",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		showAll, _ := cmd.Flags().GetBool("all")
		var tasks []domain.Task
		if showAll {
			fmt.Println("on a activer l'option all")
			tasks = todoService.ListTasks(false)
		} else {
			tasks = todoService.ListTasks(true)
		}
		for i, task := range tasks {
			fmt.Printf("%v. %s \n", i+1, task.Name)
		}
	},
}

func init() {
	listCmd.Flags().BoolP("all", "a", false, "Afficher toutes les taches")
	rootCmd.AddCommand(listCmd)
}
