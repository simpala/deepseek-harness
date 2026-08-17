package state

import (
	"bufio"
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"streameino/pkg/history"
	"streameino/internal/client"
	"github.com/cloudwego/eino/schema"
)

func HandleCommand(ctx context.Context, input string, state *ChatState, scanner *bufio.Scanner) (bool, bool) {
	if !strings.HasPrefix(input, "/") && strings.ToLower(input) != "exit" {
		return false, false
	}

	parts := strings.SplitN(input, " ", 2)
	cmd := strings.ToLower(parts[0])

	switch cmd {
	case "exit":
		// Archive any remaining complete pairs in memory on exit
		if state.HistoryEnabled && len(state.Messages) >= 2 {
			for i := 0; i+1 < len(state.Messages); i += 2 {
				userMsg := state.Messages[i]
				assistantMsg := state.Messages[i+1]
				if userMsg.Role == schema.User && assistantMsg.Role == schema.Assistant {
					history.ArchiveTransaction(userMsg, assistantMsg)
				}
			}
		}
		return true, true

	case "/options":
		fmt.Println("\n--- Available Commands ---")
		fmt.Println("  /plan [off]            - Enable or disable plan mode")
		fmt.Println("  /system <text|file.txt> - Set instructions")
		fmt.Println("  /history <on|off>      - Toggle memory (default: on)")
		fmt.Println("  /img <path> [prompt]   - Load image for one turn")
		fmt.Println("  /file <path>           - Load file for one turn")
		fmt.Println("  /tools <on [-debug]|off> - Toggle tool calling (default: on -debug true)")
		fmt.Println("  /clear                 - Wipe history")
		fmt.Println("  /models                - Switch local model")
		fmt.Println("  /openrouter            - Switch OpenRouter model")
		fmt.Println("  /llm_dir <path>        - Set LLM working directory (default: ~/llm_dir)")
		return true, false

	case "/plan":
		if len(parts) > 1 && strings.TrimSpace(strings.ToLower(parts[1])) == "off" {
			state.SetPlanMode(false)
			fmt.Println("📋 Plan mode disabled.")
		} else {
			state.SetPlanMode(true)
			fmt.Println("📋 Plan mode enabled. Agent will explore and present a plan using exit_plan_mode.")
		}
		return true, false

	case "/tools":
		if len(parts) < 2 {
			fmt.Printf("Tool calling is currently: %v (Debug: %v)\n", state.ToolsEnabled, state.ToolsDebug)
			fmt.Println("Usage: /tools on [-debug] | off")
			return true, false
		}
		args := strings.Fields(parts[1])
		if len(args) == 0 {
			fmt.Printf("Tool calling is currently: %v (Debug: %v)\n", state.ToolsEnabled, state.ToolsDebug)
			fmt.Println("Usage: /tools on [-debug] | off")
			return true, false
		}

		subCmd := strings.ToLower(args[0])
		if subCmd == "on" {
			state.ToolsEnabled = true
			state.ToolsDebug = false
			for _, arg := range args[1:] {
				if arg == "-debug" {
					state.ToolsDebug = true
					break
				}
			}
			if state.ToolRegistry != nil {
				state.ToolRegistry.SetDebug(state.ToolsDebug)
			}
			state.InitAgent(ctx)
			status := "enabled"
			if state.ToolsDebug {
				status = "enabled (with debug)"
			}
			fmt.Printf("🛠️  Tool calling is now: %s\n", status)
		} else if subCmd == "off" {
			state.ToolsEnabled = false
			state.ToolsDebug = false
			state.InitAgent(ctx)
			fmt.Println("🛠️  Tool calling is now: disabled")
		} else {
			fmt.Printf("Tool calling is currently: %v (Debug: %v)\n", state.ToolsEnabled, state.ToolsDebug)
			fmt.Println("Usage: /tools on [-debug] | off")
		}
		return true, false

	case "/img":
		if len(parts) < 2 {
			fmt.Println("❌ Usage: /img <path> [prompt]")
			return true, false
		}
		args := strings.SplitN(parts[1], " ", 2)
		path := strings.TrimSpace(args[0])
		prompt := "Describe this image."
		if len(args) > 1 {
			prompt = args[1]
		}
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Printf("❌ File error: %v\n", err)
			return true, false
		}
		mime := "image/jpeg"
		if strings.HasSuffix(strings.ToLower(path), ".png") {
			mime = "image/png"
		}
		state.EphemeralMessages = append(state.EphemeralMessages, &schema.Message{
			Role: schema.User,
			MultiContent: []schema.ChatMessagePart{
				{Type: schema.ChatMessagePartTypeText, Text: prompt},
				{
					Type: schema.ChatMessagePartTypeImageURL,
					ImageURL: &schema.ChatMessageImageURL{
						URL: fmt.Sprintf("data:%s;base64,%s", mime, base64.StdEncoding.EncodeToString(data)),
					},
				},
			},
		})
		fmt.Printf("🖼️ Image loaded for next turn. Prompt: %s\n", prompt)
		return true, false

	case "/file":
		if len(parts) < 2 {
			fmt.Println("❌ Usage: /file <path/to/file.txt>")
			return true, false
		}
		path := strings.TrimSpace(parts[1])
		content, err := os.ReadFile(path)
		if err != nil {
			fmt.Printf("❌ Error reading file: %v\n", err)
			return true, false
		}
		state.EphemeralMessages = append(state.EphemeralMessages, &schema.Message{
			Role:    schema.User,
			Content: fmt.Sprintf("Context from file '%s':\n\n%s", path, string(content)),
		})
		fmt.Printf("📂 File '%s' (%d bytes) loaded for the next turn.\n", path, len(content))
		return true, false

	case "/system":
		if len(parts) < 2 {
			fmt.Printf("Current System Prompt: %s\n", state.SystemPrompt)
			return true, false
		}
		val := strings.TrimSpace(parts[1])
		if strings.HasSuffix(val, ".txt") {
			content, err := os.ReadFile(val)
			if err == nil {
				state.SystemPrompt = strings.TrimSpace(string(content))
				state.InitAgent(ctx)
				fmt.Println("✅ System prompt updated from file.")
			}
		} else {
			state.SystemPrompt = val
			state.InitAgent(ctx)
			fmt.Println("✅ System prompt updated.")
		}
		return true, false

	case "/history":
		if len(parts) < 2 {
			fmt.Printf("📜 History is now: %v\n", state.HistoryEnabled)
			fmt.Println("Usage: /history on|off")
			return true, false
		}
		state.HistoryEnabled = strings.Contains(parts[1], "on")
		if !state.HistoryEnabled {
			state.Messages = nil
		}
		fmt.Printf("📜 History is now: %v\n", state.HistoryEnabled)
		return true, false

	case "/clear":
		state.Messages = nil
		state.EphemeralMessages = nil
		fmt.Println("🧹 Cleared.")
		return true, false

	case "/llm_dir":
		if len(parts) < 2 {
			fmt.Printf("Current LLM Directory: %s\n", state.LLMDir)
			return true, false
		}
		path := strings.TrimSpace(parts[1])
		if strings.HasPrefix(path, "~") {
			home, _ := os.UserHomeDir()
			path = filepath.Join(home, path[1:])
		}
		absPath, err := filepath.Abs(path)
		if err != nil {
			fmt.Printf("❌ Invalid path: %v\n", err)
			return true, false
		}
		state.LLMDir = absPath
		os.MkdirAll(state.LLMDir, 0755)

		// Update tools that need the LLMDir
		state.ToolRegistry.SetAllowedDir(state.LLMDir)

		state.InitAgent(ctx)
		fmt.Printf("✅ LLM Directory set to: %s\n", state.LLMDir)
		return true, false

	case "/models":
		if state.BaseURL == "https://openrouter.ai/api/v1" {
			state.BaseURL = "http://localhost:8080/v1"
			state.APIKey = "none"
		}
		models, err := client.GetAllModels(state.BaseURL)
		if err != nil {
			fmt.Printf("❌ Failed to get models: %v\n", err)
			return true, false
		}
		fmt.Println("\nAvailable Models:")
		for i, m := range models {
			active := ""
			if m.Status.Value == "loaded" {
				active = " [ACTIVE]"
			}
			fmt.Printf("[%d] %s%s\n", i+1, m.ID, active)
		}
		fmt.Print("Select number: ")
		if scanner.Scan() {
			if idx, err := strconv.Atoi(scanner.Text()); err == nil && idx > 0 && idx <= len(models) {
				newModel := models[idx-1].ID
				if m, err := client.UpdateClient(ctx, newModel, state.BaseURL, state.APIKey); err == nil {
					state.ChatModel = m
					state.ModelName = newModel
					state.InitAgent(ctx)
					fmt.Printf("Loaded: %s\n", newModel)
				} else {
					fmt.Printf("❌ Failed to update model: %v\n", err)
				}
			}
		}
		return true, false

	case "/openrouter":
		apiKey := os.Getenv("OPENROUTER_API_KEY")
		if apiKey == "" {
			fmt.Println("❌ Error: OPENROUTER_API_KEY is not set in environment. Please set it to proceed.")
			return true, false
		}
		models, err := client.GetOpenRouterFreeModels(apiKey)
		if err != nil {
			fmt.Printf("❌ Failed to get OpenRouter models: %v\n", err)
			return true, false
		}
		if len(models) == 0 {
			fmt.Println("❌ No free models found on OpenRouter.")
			return true, false
		}
		fmt.Println("\nAvailable OpenRouter Free Models:")
		for i, m := range models {
			active := ""
			if state.BaseURL == "https://openrouter.ai/api/v1" && state.ModelName == m.ID {
				active = " [ACTIVE]"
			}
			fmt.Printf("[%d] %s (Name: %s)%s\n", i+1, m.ID, m.Name, active)
		}
		fmt.Print("Select number: ")
		if scanner.Scan() {
			if idx, err := strconv.Atoi(scanner.Text()); err == nil && idx > 0 && idx <= len(models) {
				newModel := models[idx-1].ID
				openrouterURL := "https://openrouter.ai/api/v1"
				if m, err := client.UpdateClient(ctx, newModel, openrouterURL, apiKey); err == nil {
					state.BaseURL = openrouterURL
					state.APIKey = apiKey
					state.ChatModel = m
					state.ModelName = newModel
					state.InitAgent(ctx)
					fmt.Printf("Loaded OpenRouter Model: %s\n", newModel)
				} else {
					fmt.Printf("❌ Failed to update OpenRouter model: %v\n", err)
				}
			} else {
				fmt.Println("❌ Invalid selection.")
			}
		}
		return true, false
	}
	return false, false
}
