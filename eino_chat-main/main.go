package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"streameino/internal/stream"
	"streameino/pkg/state"
	"streameino/pkg/tools"
)

func main() {
	// Setup signal trapping
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	rootCtx := context.Background()

	// Default LLMDir
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("Failed to get home directory: %v\n", err)
		os.Exit(1)
	}
	defaultLLMDir := filepath.Join(home, "llm_dir")
	if err := os.MkdirAll(defaultLLMDir, 0755); err != nil {
		fmt.Printf("Failed to create LLM directory: %v\n", err)
		os.Exit(1)
	}

	todoStore := tools.NewTodoStore(false)
	cliHandler := tools.NewCLIQuestionHandler(os.Stdin, os.Stdout)

	chatState := &state.ChatState{
		BaseURL:         "http://localhost:8080/v1",
		SystemPrompt:    state.DefaultSystemPrompt,
		LLMDir:          defaultLLMDir,
		HistoryEnabled: true,
		ToolsEnabled:    true,
		ToolsDebug:      true,
		TodoStore:       todoStore,
		QuestionHandler: cliHandler,
	}

	// Initialize tool registry
	registry, err := tools.NewRegistry(rootCtx, defaultLLMDir, todoStore, cliHandler, chatState)
	if err != nil {
		fmt.Printf("Failed to initialize tools: %v\n", err)
		os.Exit(1)
	}

	chatState.ToolRegistry = registry

	todoStore.SetOnUpdate(func() {
		chatState.InitAgent(context.Background())
	})

	// Load initial model
	if err := chatState.LoadModel(rootCtx); err != nil {
		fmt.Printf("Failed to load model: %v\n", err)
		// Don't return, allow user to set it or try again
	}

	// Prepare Streamer
	streamer := stream.NewChatStreamer(chatState)

	scanner := bufio.NewScanner(os.Stdin)
	buf := make([]byte, 1024*1024)
	scanner.Buffer(buf, 1024*1024)

	fmt.Printf("\n--- Active: %s ---\n", chatState.ModelName)

	for {
		fmt.Print("\nUser > ")
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		handled, shouldExit := state.HandleCommand(rootCtx, input, chatState, scanner)
		if shouldExit {
			break
		}
		if handled {
			continue
		}

		// Process Input via Streamer
		err := streamer.Process(rootCtx, input, sigs)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	}
}
