package tools

import (
	"fmt"
	"strings"
	"testing"
)

func TestFormatToolArgs(t *testing.T) {
	tests := []struct {
		name     string
		toolName string
		args     string
		expected string
	}{
		{
			name:     "write_file",
			toolName: "write_file",
			args:     `{"path": "test.txt", "content": "hello world"}`,
			expected: `(path="test.txt")`,
		},
		{
			name:     "run_command",
			toolName: "run_command",
			args:     `{"command": "ls", "arguments": ["-l", "-a"]}`,
			expected: `(command="ls", arguments=["-l", "-a"])`,
		},
		{
			name:     "string_replace",
			toolName: "string_replace",
			args:     `{"file_path": "main.go", "old_text": "foo", "new_text": "bar"}`,
			expected: `(file_path="main.go", old_text="foo", new_text="bar")`,
		},
		{
			name:     "truncation",
			toolName: "write_file",
			args:     fmt.Sprintf(`{"path": "%s", "content": "ignored"}`, strings.Repeat("a", 150)),
			expected: fmt.Sprintf(`(path="%s...")`, strings.Repeat("a", 100)),
		},
		{
			name:     "unknown tool",
			toolName: "unknown",
			args:     `{"a": 1, "b": "test"}`,
			expected: `(a=1, b="test")`,
		},
		{
			name:     "UTF-8 safety",
			toolName: "duckduckgo_text_search",
			args:     `{"query": "こんにちは世界！"}`,
			expected: `(query="こんにちは世界！")`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatToolArgs(tt.toolName, tt.args)
			if got != tt.expected {
				t.Errorf("FormatToolArgs() = %v, want %v", got, tt.expected)
			}
		})
	}
}
