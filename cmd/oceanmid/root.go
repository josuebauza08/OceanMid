package main

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "oceanmid",
	Short: "OceanMid is a CLI to interact with Ollama models",
	Long:  `A fast and easy way to ask questions to Gemma and other models running on Ollama.`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Root flags can be added here
}
