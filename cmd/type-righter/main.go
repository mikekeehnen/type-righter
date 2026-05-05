package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	internal "github.com/mikekeehnen/type-righter/internal/app"
	"github.com/mikekeehnen/type-righter/internal/prompt"
)

func main() {
	var promptFile string
	var promptText string

	flag.StringVar(&promptFile, "prompt-file", "", "path to a text file to type")
	flag.StringVar(&promptText, "prompt", "", "inline prompt text to type")
	flag.Parse()

	source := prompt.ResolveSource(prompt.Config{
		PromptText: promptText,
		PromptFile: promptFile,
	})

	loadedPrompt, err := source.Load(context.Background())
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: unable to load prompt source (%v); using default prompt\n", err)
		loadedPrompt = ""
	}

	p := tea.NewProgram(internal.InitialModel(loadedPrompt))
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
