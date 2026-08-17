package client

import (
	"context"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino-ext/components/model/openrouter"
)

func UpdateClient(ctx context.Context, name, baseURL, apiKey string) (model.ToolCallingChatModel, error) {
	if strings.Contains(baseURL, "openrouter.ai") {
		return openrouter.NewChatModel(ctx, &openrouter.Config{
			APIKey:  apiKey,
			Model:   name,
			BaseURL: baseURL,
		})
	}

	return openai.NewChatModel(ctx, &openai.ChatModelConfig{
		APIKey: apiKey, Model: name, BaseURL: baseURL,
	})
}
