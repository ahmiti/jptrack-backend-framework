package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "jptrack",
	Short: "JPTRACK backend framework",
	Long:  "Microservice JPTRACK — lancez avec un sous-commande : api, worker, scheduler, consumer",
}

// Execute est le point d'entrée principal.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(apiCmd)
	rootCmd.AddCommand(workerCmd)
	rootCmd.AddCommand(schedulerCmd)
	rootCmd.AddCommand(consumerCmd)
}
