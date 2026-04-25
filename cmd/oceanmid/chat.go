package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"oceanmid/internal/ollama"
	"github.com/spf13/cobra"
)

var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "Inicia una sesión de chat interactiva con el modelo",
	Long:  `Permite mantener una conversación fluida con el modelo Gemma sin salir de la terminal.`,
	Run: func(cmd *cobra.Command, args []string) {
		client, err := ollama.NewClient()
		if err != nil {
			fmt.Printf("Error conectando a Ollama: %v\n", err)
			os.Exit(1)
		}

		scanner := bufio.NewScanner(os.Stdin)
		fmt.Printf("--- Chat con %s iniciado ---\n", modelName)
		fmt.Println("Escribe 'salir' o 'exit' para terminar.")

		for {
			fmt.Print("\n>> ")
			if !scanner.Scan() {
				break
			}

			input := scanner.Text()
			cleanInput := strings.ToLower(strings.TrimSpace(input))

			if cleanInput == "salir" || cleanInput == "exit" {
				fmt.Println("¡Adiós!")
				break
			}

			if cleanInput == "" {
				continue
			}

			err = client.Ask(context.Background(), modelName, input, os.Stdout)
			if err != nil {
				fmt.Printf("\nError: %v\n", err)
			}
		}
	},
}

func init() {
	chatCmd.Flags().StringVarP(&modelName, "model", "m", "gemma", "Modelo a usar para el chat")
	rootCmd.AddCommand(chatCmd)
}
