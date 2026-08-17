package tools

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/jedib0t/go-pretty/v6/text"
)

type LoggingMiddleware struct {
	adk.BaseChatModelAgentMiddleware
	Debug bool
}

func (m *LoggingMiddleware) renderToolBox(name string, argsJSON string, duration time.Duration, isStreaming bool, err error) {
	tw := table.NewWriter()
	tw.SetStyle(table.StyleRounded)
	tw.Style().Options.DrawBorder = true
	tw.Style().Options.SeparateRows = false
	tw.Style().Options.SeparateColumns = false
	tw.Style().Box.PaddingLeft = "  "
	tw.Style().Box.PaddingRight = "  "

	// Fixed width of 80 characters
	tw.SetColumnConfigs([]table.ColumnConfig{
		{Number: 1, WidthMax: 74}, // 80 - 4 (borders) - 2 (padding)
	})

	title := fmt.Sprintf("Tool: %s", name)
	if isStreaming {
		title += " (streaming)"
	}
	tw.SetTitle(title)

	summary := FormatToolArgs(name, argsJSON)
	if summary == "" {
		summary = "No arguments"
	}
	// Remove outer parentheses from FormatToolArgs if present for cleaner box look
	summary = strings.TrimPrefix(summary, "(")
	summary = strings.TrimSuffix(summary, ")")

	tw.AppendRow(table.Row{fmt.Sprintf("• %s", summary)})

	if err != nil {
		tw.AppendRow(table.Row{fmt.Sprintf("• %s", text.FgRed.Sprint("Error: ", err))})
	} else if duration > 0 {
		tw.AppendRow(table.Row{fmt.Sprintf("• Processed in %s", duration.Round(time.Millisecond))})
	}

	fmt.Println()
	fmt.Println(tw.Render())
}

func (m *LoggingMiddleware) WrapInvokableToolCall(ctx context.Context, endpoint adk.InvokableToolCallEndpoint, tCtx *adk.ToolContext) (adk.InvokableToolCallEndpoint, error) {
	return func(ctx context.Context, argsJSON string, opts ...tool.Option) (string, error) {
		name := tCtx.Name
		start := time.Now()

		res, err := endpoint(ctx, argsJSON, opts...)

		duration := time.Since(start)
		m.renderToolBox(name, argsJSON, duration, false, err)

		if err != nil {
			// Catch the error and return it to the LLM as a string
			return fmt.Sprintf("Error: %v", err), nil
		}
		return res, nil
	}, nil
}

func (m *LoggingMiddleware) WrapStreamableToolCall(ctx context.Context, endpoint adk.StreamableToolCallEndpoint, tCtx *adk.ToolContext) (adk.StreamableToolCallEndpoint, error) {
	return func(ctx context.Context, argsJSON string, opts ...tool.Option) (*schema.StreamReader[string], error) {
		name := tCtx.Name
		start := time.Now()

		res, err := endpoint(ctx, argsJSON, opts...)

		duration := time.Since(start)
		m.renderToolBox(name, argsJSON, duration, true, err)

		if err != nil {
			return schema.StreamReaderFromArray([]string{fmt.Sprintf("Error during setup: %v", err)}), nil
		}
		return res, nil
	}, nil
}
