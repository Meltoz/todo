package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [titre]",
	Short: "Ajoute une nouvelle tache dans la liste",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		titre := args[0]
		task, err := todoService.AddTask(titre)
		if err != nil {
			fmt.Println("Une erreur est survenue lors de l'ajout de la tache")
			return
		}
		fmt.Printf("Ajout de la tache '%s' dans la liste\n", task.Name)
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
