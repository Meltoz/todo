package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var finishCmd = &cobra.Command{
	Use:   "finish <index>",
	Short: "Termine une action",
	Long:  "La commande permet de terminée une tache",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		index, err := strconv.Atoi(args[0])

		if err != nil {
			fmt.Printf("La valeur doit etre un chiffre\n")
			return
		}

		taskCompleted, err := todoService.FinishTask(index)
		if err != nil {
			fmt.Printf("Une erreur est survenue \n")
			return
		}
		fmt.Printf("La Tache '%s' a été completé\n", taskCompleted.Name)

	},
}

func init() {
	rootCmd.AddCommand(finishCmd)
}
