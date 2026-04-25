package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"oceanmid/internal/ollama"
	"github.com/spf13/cobra"
)

var modelName string

var askCmd = &cobra.Command{
	Use:   "ask [prompt]",
	Short: "Ask a question to the model",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		prompt := strings.Join(args, " ")
		
		client, err := ollama.NewClient()
		if err != nil {
			fmt.Printf("Error connecting to Ollama: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Querying %s...\n", modelName)
		err = client.Ask(context.Background(), modelName, prompt, os.Stdout)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	askCmd.Flags().StringVarP(&modelName, "model", "m", "gemma", "Model name to use (default is gemma)")
	rootCmd.AddCommand(askCmd)
}
