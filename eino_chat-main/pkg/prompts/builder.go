package prompts

import (
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
)

// InjectTimestamp appends the current date and time to the base prompt.
func InjectTimestamp(basePrompt string) string {
	timestamp := time.Now().Format(time.RFC1123)
	return fmt.Sprintf("%s\n\n[Current Time: %s]", basePrompt, timestamp)
}

// BuildSystemPromptWithTools dynamically builds a system prompt that includes
// tool descriptions for models that benefit from explicit tool instructions.
func BuildSystemPromptWithTools(basePrompt string, tools []*schema.ToolInfo) string {
	if len(tools) == 0 || basePrompt == "" {
		return basePrompt
	}

	var sb strings.Builder
	sb.WriteString(basePrompt)
	sb.WriteString("\n\n--- Available Tools ---\n")

	for _, tool := range tools {
		sb.WriteString(fmt.Sprintf("\n🔧 %s: %s\n", tool.Name, tool.Desc))
	}

	sb.WriteString("\n---\nWhen a tool is needed, call it using the appropriate function name with its parameters.")
	return sb.String()
}
