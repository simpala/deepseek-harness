package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type AskUserQuestionTool struct {
	handler UserQuestionHandler
}

func NewAskUserQuestionTool(handler UserQuestionHandler) *AskUserQuestionTool {
	return &AskUserQuestionTool{handler: handler}
}

func (t *AskUserQuestionTool) SetHandler(handler UserQuestionHandler) {
	t.handler = handler
}

func (t *AskUserQuestionTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "ask_user_question",
		Desc: "Ask the user a concise question when you need confirmation, a choice, or missing information before proceeding. Send one or more questions, each with a stable id that will be echoed in the answer.",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"questions": {
				Type:     schema.Array,
				Desc:     "Questions to ask the user before continuing.",
				Required: true,
				ElemInfo: &schema.ParameterInfo{
					Type: schema.Object,
					SubParams: map[string]*schema.ParameterInfo{
						"id": {
							Type:     schema.String,
							Desc:     "Stable id for this question; echoed in the answer.",
							Required: true,
						},
						"question": {
							Type:     schema.String,
							Desc:     "The specific question to ask the user.",
							Required: true,
						},
						"header": {
							Type:     schema.String,
							Desc:     "Optional short heading for the question, such as \"Confirm\" or \"Choose Mode\".",
							Required: false,
						},
						"options": {
							Type:     schema.Array,
							Desc:     "Optional choices to show the user. If you recommend one, put it first and append \"(Recommended)\" to that label.",
							Required: false,
							ElemInfo: &schema.ParameterInfo{
								Type: schema.Object,
								SubParams: map[string]*schema.ParameterInfo{
									"label": {
										Type:     schema.String,
										Desc:     "Short user-facing option label.",
										Required: true,
									},
									"description": {
										Type:     schema.String,
										Desc:     "One sentence explaining the tradeoff or impact.",
										Required: false,
									},
								},
							},
						},
						"multi_select": {
							Type:     schema.Boolean,
							Desc:     "Whether the user may select more than one option. Defaults to false.",
							Required: false,
						},
					},
				},
			},
		}),
	}, nil
}

type askUserQuestionArgs struct {
	Questions []Question `json:"questions"`
}

type askUserQuestionResult struct {
	Answers []QuestionAnswer `json:"answers"`
}

func (t *AskUserQuestionTool) InvokableRun(ctx context.Context, argsJSON string, opts ...tool.Option) (string, error) {
	if t.handler == nil {
		return "", fmt.Errorf("no user question handler registered")
	}

	var args askUserQuestionArgs
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return "", fmt.Errorf("invalid json arguments: %w", err)
	}

	if len(args.Questions) == 0 {
		return "", fmt.Errorf("invalid ask_user_question: questions list cannot be empty")
	}

	answers, err := t.handler.AskQuestions(ctx, args.Questions)
	if err != nil {
		return "", fmt.Errorf("failed to ask user question: %w", err)
	}

	res := askUserQuestionResult{Answers: answers}
	resBytes, err := json.Marshal(res)
	if err != nil {
		return "", fmt.Errorf("failed to marshal answers: %w", err)
	}

	return string(resBytes), nil
}
