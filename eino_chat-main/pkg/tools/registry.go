package tools

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
)

// Registry manages the set of tools available to the agent.
type Registry struct {
	injected []tool.BaseTool
	others   []tool.BaseTool
	debug    bool
	llmDir   string

	todoStore       *TodoStore
	questionHandler UserQuestionHandler
	planCtrl        PlanModeController

	todoTool     *TodoWriteTool
	askUserTool  *AskUserQuestionTool
	exitPlanTool *ExitPlanModeTool
}

// NewRegistry creates a new Registry with initialized tools.
func NewRegistry(ctx context.Context, llmDir string, store *TodoStore, handler UserQuestionHandler, planCtrl PlanModeController) (*Registry, error) {
	searchTool, err := NewDuckDuckGoSearchTool(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize DuckDuckGo search tool: %w", err)
	}

	if store == nil {
		store = NewTodoStore(false)
	}

	todoTool := NewTodoWriteTool(store)
	askUserTool := NewAskUserQuestionTool(handler)
	exitPlanTool := NewExitPlanModeTool(planCtrl, handler)

	r := &Registry{
		injected: []tool.BaseTool{
			searchTool,
			todoTool,
			askUserTool,
			exitPlanTool,
		},
		others: []tool.BaseTool{
			&CodeIndexerTool{llmDir: llmDir},
			&IndexMetadataUpdaterTool{llmDir: llmDir},
			&IndexReaderTool{llmDir: llmDir},
		},
		llmDir:          llmDir,
		todoStore:       store,
		questionHandler: handler,
		planCtrl:        planCtrl,
		todoTool:        todoTool,
		askUserTool:     askUserTool,
		exitPlanTool:    exitPlanTool,
	}

	return r, nil
}

// GetTools returns the list of all tools (both injected and others) in the registry.
func (r *Registry) GetTools() []tool.BaseTool {
	all := make([]tool.BaseTool, 0, len(r.injected)+len(r.others))
	all = append(all, r.injected...)
	all = append(all, r.others...)
	return all
}

// GetInjectedTools returns only the tools that should be injected into the system prompt.
func (r *Registry) GetInjectedTools() []tool.BaseTool {
	return r.injected
}

// SetDebug updates the debug flag for the registry.
func (r *Registry) SetDebug(debug bool) {
	r.debug = debug
}

// SetAllowedDir updates the allowed directory for all tools that support it.
func (r *Registry) SetAllowedDir(dir string) {
	r.llmDir = dir
	for _, t := range r.GetTools() {
		if setter, ok := t.(interface{ SetAllowedDir(string) }); ok {
			setter.SetAllowedDir(dir)
		}
	}
}

func (r *Registry) SetQuestionHandler(handler UserQuestionHandler) {
	r.questionHandler = handler
	if r.askUserTool != nil {
		r.askUserTool.SetHandler(handler)
	}
	if r.exitPlanTool != nil {
		r.exitPlanTool.SetHandler(handler)
	}
}

func (r *Registry) SetPlanModeController(planCtrl PlanModeController) {
	r.planCtrl = planCtrl
	if r.exitPlanTool != nil {
		r.exitPlanTool.SetController(planCtrl)
	}
}
