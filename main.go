package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/joho/godotenv"
	"github.com/ralaruri/tpuf-tui/internal/api"
	"github.com/ralaruri/tpuf-tui/internal/tui"
)

func main() {
	// Load .env file if present
	godotenv.Load()

	client, err := api.NewClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintln(os.Stderr, "Set TURBOPUFFER_API_KEY environment variable or add it to .env file")
		os.Exit(1)
	}

	model := tui.NewModel(client)
	p := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
