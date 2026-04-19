package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var cleanCmd = &cobra.Command{
	Use:   "clean",
	Short: "Permet de nettoyer toutes les taches terminé",
	Args:  cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		todoService.Clean()
		fmt.Println("Le nettoyage des taches a été terminé")
	},
}

func init() {
	rootCmd.AddCommand(cleanCmd)
}
