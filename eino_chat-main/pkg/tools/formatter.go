package tools

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// FormatToolArgs returns a concise summary of the tool call's arguments.
func FormatToolArgs(name, argsJSON string) string {
	var args map[string]interface{}
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return ""
	}

	truncate := func(s string, maxLen int) string {
		if utf8.RuneCountInString(s) <= maxLen {
			return s
		}
		var count int
		for i := range s {
			if count == maxLen {
				return s[:i] + "..."
			}
			count++
		}
		return s
	}

	var formatVal func(v interface{}) string
	formatVal = func(v interface{}) string {
		switch val := v.(type) {
		case string:
			return fmt.Sprintf("%q", truncate(val, 100))
		case []interface{}:
			items := make([]string, 0, len(val))
			for _, item := range val {
				items = append(items, formatVal(item))
			}
			return "[" + strings.Join(items, ", ") + "]"
		default:
			return fmt.Sprintf("%v", val)
		}
	}

	var summary strings.Builder
	importantKeys := []string{}

	switch name {
	case "write_file", "read_file", "create_directory", "get_file_info":
		importantKeys = []string{"path"}
	case "move_file":
		importantKeys = []string{"source", "destination"}
	case "run_command":
		importantKeys = []string{"command", "arguments"}
	case "string_replace":
		importantKeys = []string{"file_path", "old_text", "new_text"}
	case "duckduckgo_text_search":
		importantKeys = []string{"query"}
	case "list_directory":
		importantKeys = []string{"path"}
	}

	if len(importantKeys) > 0 {
		for _, k := range importantKeys {
			if v, ok := args[k]; ok {
				if summary.Len() > 0 {
					summary.WriteString(", ")
				}
				summary.WriteString(fmt.Sprintf("%s=%s", k, formatVal(v)))
			}
		}
	} else {
		// Fallback for unknown tools: show all arguments
		keys := make([]string, 0, len(args))
		for k := range args {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if summary.Len() > 0 {
				summary.WriteString(", ")
			}
			summary.WriteString(fmt.Sprintf("%s=%s", k, formatVal(args[k])))
		}
	}

	if summary.Len() > 0 {
		res := summary.String()
		// Also truncate the final summary if it's exceptionally long
		res = truncate(res, 300)
		return "(" + res + ")"
	}
	return ""
}
