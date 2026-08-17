package state

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/middlewares/filesystem"
	"github.com/cloudwego/eino/adk/middlewares/patchtoolcalls"
	"github.com/cloudwego/eino/adk/middlewares/plantask"
	"github.com/cloudwego/eino/adk/middlewares/reduction"
	"github.com/cloudwego/eino/adk/middlewares/skill"
	"github.com/cloudwego/eino/adk/middlewares/summarization"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"

	"streameino/internal/client"
	"streameino/pkg/prompts"
	"streameino/pkg/tools"
)

const DefaultSystemPrompt = "You are a helpful assistant."

type ChatState struct {
	ModelName         string
	ChatModel         model.ToolCallingChatModel
	Messages          []*schema.Message
	EphemeralMessages []*schema.Message
	SystemPrompt      string
	HistoryEnabled    bool
	BaseURL           string
	APIKey            string
	LLMDir            string
	ToolsEnabled      bool
	ToolsDebug        bool
	ToolRegistry      *tools.Registry
	Agent             adk.Agent
}

func (s *ChatState) LoadModel(ctx context.Context) error {
	var err error
	if s.APIKey == "" {
		s.APIKey = "none"
	}
	s.ModelName, err = client.GetLoadedModel(s.BaseURL)
	if err != nil {
		return err
	}
	s.ChatModel, err = client.UpdateClient(ctx, s.ModelName, s.BaseURL, s.APIKey)
	if err != nil {
		return err
	}

	return s.InitAgent(ctx)
}

func (s *ChatState) InitAgent(ctx context.Context) error {
	if s.ChatModel == nil {
		return fmt.Errorf("ChatModel not initialized")
	}

	// Use a non-cancellable context for initialization to ensure it completes
	initCtx := context.Background()

	config := &adk.ChatModelAgentConfig{
		Name:          "StreamEinoAgent",
		Description:   "A versatile agent capable of managing files and assisting with various tasks.",
		Instruction:   s.SystemPrompt,
		Model:         s.ChatModel,
		MaxIterations: 100,
	}

	if s.ToolsEnabled && s.ToolRegistry != nil {
		s.ToolRegistry.SetDebug(s.ToolsDebug)
		injectedTools := s.ToolRegistry.GetInjectedTools()
		allTools := s.ToolRegistry.GetTools()

		// Collect tool infos for ONLY injected tools to build enhanced prompt
		toolInfos := make([]*schema.ToolInfo, 0, len(injectedTools))
		for _, t := range injectedTools {
			if info, err := t.Info(initCtx); err == nil {
				toolInfos = append(toolInfos, info)
			}
		}
		config.Instruction = prompts.BuildSystemPromptWithTools(s.SystemPrompt, toolInfos)

		config.ToolsConfig = adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: allTools,
			},
		}

		// Initialize Middlewares
		patchMW, err := patchtoolcalls.New(initCtx, nil)
		if err != nil {
			return fmt.Errorf("failed to initialize patchtoolcalls middleware: %w", err)
		}

		summarizationMW, err := summarization.New(initCtx, &summarization.Config{
			Model: s.ChatModel,
			Trigger: &summarization.TriggerCondition{
				ContextTokens: 100000,
			},
		})
		if err != nil {
			return fmt.Errorf("failed to initialize summarization middleware: %w", err)
		}

		// Ensure base directories exist
		if err := os.MkdirAll(s.LLMDir, 0755); err != nil {
			return fmt.Errorf("failed to create LLM directory: %w", err)
		}
		if err := os.MkdirAll(filepath.Join(s.LLMDir, "skills"), 0755); err != nil {
			return fmt.Errorf("failed to create skills directory: %w", err)
		}
		if err := os.MkdirAll(filepath.Join(s.LLMDir, "tasks"), 0755); err != nil {
			return fmt.Errorf("failed to create tasks directory: %w", err)
		}

		// Local Backend for Filesystem and others
		be, err := tools.NewSafeLocalBackend(initCtx, s.LLMDir)
		if err != nil {
			return fmt.Errorf("failed to initialize safe local backend: %w", err)
		}

		reductionMW, err := reduction.New(initCtx, &reduction.Config{
			Backend:           be,
			MaxTokensForClear: 100000,
		})
		if err != nil {
			return fmt.Errorf("failed to initialize reduction middleware: %w", err)
		}

		fsMW, err := filesystem.New(initCtx, &filesystem.MiddlewareConfig{
			Backend:        be,
			StreamingShell: be, // local.Backend implements StreamingShell
		})
		if err != nil {
			return fmt.Errorf("failed to initialize filesystem middleware: %w", err)
		}

		skillBe, err := skill.NewBackendFromFilesystem(initCtx, &skill.BackendFromFilesystemConfig{
			Backend: be,
			BaseDir: filepath.Join(s.LLMDir, "skills"), // Assuming skills are in LLMDir/skills
		})
		if err != nil {
			return fmt.Errorf("failed to initialize skill backend: %w", err)
		}

		skillMW, err := skill.NewMiddleware(initCtx, &skill.Config{
			Backend: skillBe,
		})
		if err != nil {
			return fmt.Errorf("failed to initialize skill middleware: %w", err)
		}

		planTaskMW, err := plantask.New(initCtx, &plantask.Config{
			Backend: be,
			BaseDir: filepath.Join(s.LLMDir, "tasks"),
		})
		if err != nil {
			return fmt.Errorf("failed to initialize plantask middleware: %w", err)
		}

		loggingMW := &tools.LoggingMiddleware{
			Debug: s.ToolsDebug,
		}

		config.Handlers = []adk.ChatModelAgentMiddleware{
			patchMW,
			summarizationMW,
			reductionMW,
			loggingMW,
			fsMW,
			skillMW,
			planTaskMW,
		}
	}

	agent, err := adk.NewChatModelAgent(initCtx, config)
	if err != nil {
		return fmt.Errorf("failed to create agent: %w", err)
	}

	s.Agent = agent
	return nil
}
