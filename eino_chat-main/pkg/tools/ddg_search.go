package tools

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/eino-ext/components/tool/duckduckgo/v2"
	"github.com/cloudwego/eino/components/tool"
)

// NewDuckDuckGoSearchTool initializes the DuckDuckGo search tool with default configuration.
func NewDuckDuckGoSearchTool(ctx context.Context) (tool.BaseTool, error) {
	searchTool, err := duckduckgo.NewTextSearchTool(ctx, &duckduckgo.Config{
		MaxResults: 5,
		Timeout:    30 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize DuckDuckGo search tool: %w", err)
	}
	return searchTool, nil
}
