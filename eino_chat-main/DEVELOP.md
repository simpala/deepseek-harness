# Developer Documentation

Welcome to the StreamEino project! This document provides information on the project structure, the tool registry pattern, and how to contribute to the codebase.

## Project Structure

- `main.go`: The entry point of the application. It initializes the chat state, tools, and the CLI loop.
- `internal/`: Contains internal logic and utilities.
    - `client/`: HTTP clients for interacting with local LLM servers.
    - `stream/`: Logic for handling streaming responses from the agent.
- `pkg/`: Contains public packages.
    - `history/`: Manages chat history and archival.
    - `prompts/`: Logic for building system prompts and injecting context.
    - `state/`: Manages the application state, including command handling (`commands.go`) and agent initialization (`chatstate.go`).
    - `tools/`: Contains individual tool implementations and the tool registry.

## Tool Registry Pattern

We use a registry pattern to manage tools available to the agent. This makes it easy to add or remove tools.

### How to Add a New Tool

1. **Create a New Tool File**: Create a new `.go` file in `pkg/tools/` (e.g., `my_new_tool.go`).
2. **Implement the Tool**: Your tool should implement the `tool.BaseTool` interface from the Eino framework.
    ```go
    package tools

    import (
        "context"
        "github.com/cloudwego/eino/components/tool"
        "github.com/cloudwego/eino/schema"
    )

    type MyNewTool struct{}

    func (t *MyNewTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
        // Return tool metadata and parameters
    }

    func (t *MyNewTool) InvokableRun(ctx context.Context, argsJSON string, opts ...tool.Option) (string, error) {
        // Implementation of tool logic
    }
    ```
3. **Register the Tool**: Open `pkg/tools/registry.go` and add your new tool to the `tools` slice in the `NewRegistry` function.
    ```go
    r := &Registry{
        tools: []tool.BaseTool{
            // ... other tools
            &MyNewTool{},
        },
    }
    ```

### How to Remove a Tool

1. **Unregister the Tool**: Open `pkg/tools/registry.go` and remove the tool from the `tools` slice in the `NewRegistry` function.
2. **Delete the Tool File**: Delete the corresponding `.go` file in `pkg/tools/`.

## Best Practices

- **Keep Files Small**: Aim to keep individual files under 500 lines of code.
- **Error Handling**: Always handle errors explicitly and provide descriptive error messages. Avoid ignoring errors with `_`.
- **Eino Framework**: Follow the patterns and best practices provided by the Eino framework for agentic behavior and tool integration.
