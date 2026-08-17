package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type PlanModeController interface {
	IsPlanMode() bool
	SetPlanMode(active bool)
}

type ExitPlanModeTool struct {
	controller PlanModeController
	handler    UserQuestionHandler
}

func NewExitPlanModeTool(controller PlanModeController, handler UserQuestionHandler) *ExitPlanModeTool {
	return &ExitPlanModeTool{
		controller: controller,
		handler:    handler,
	}
}

func (t *ExitPlanModeTool) SetHandler(handler UserQuestionHandler) {
	t.handler = handler
}

func (t *ExitPlanModeTool) SetController(controller PlanModeController) {
	t.controller = controller
}

func (t *ExitPlanModeTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "exit_plan_mode",
		Desc: "Use only in plan mode. Present your plan for the user's review and, on approval, leave plan mode. Send the COMPLETE plan as markdown, starting with a # heading that names it. The user may approve (carry out the plan from your next step) or keep planning — their feedback comes back in the tool result; revise and present again.",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"plan": {
				Type:     schema.String,
				Desc:     "The complete plan, as markdown, starting with a # heading that names it.",
				Required: true,
			},
		}),
	}, nil
}

type exitPlanModeArgs struct {
	Plan string `json:"plan"`
}

func (t *ExitPlanModeTool) InvokableRun(ctx context.Context, argsJSON string, opts ...tool.Option) (string, error) {
	if t.controller != nil && !t.controller.IsPlanMode() {
		return "", fmt.Errorf("exit_plan_mode is only available in plan mode")
	}

	var args exitPlanModeArgs
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return "", fmt.Errorf("invalid json arguments: %w", err)
	}

	trimmedPlan := strings.TrimSpace(args.Plan)
	if trimmedPlan == "" || !strings.HasPrefix(trimmedPlan, "#") {
		return "", fmt.Errorf("exit_plan_mode requires a non-empty markdown plan starting with a # heading")
	}

	if t.handler == nil {
		return "", fmt.Errorf("no user question handler registered to review plan")
	}

	question := Question{
		ID:       "plan-review",
		Header:   "Plan Review",
		Question: fmt.Sprintf("Approve this plan and leave plan mode?\n\n---\n%s\n---", trimmedPlan),
		Options: []QuestionOption{
			{
				Label:       "Approve",
				Description: "Leave plan mode; the plan is carried out from the next step.",
			},
			{
				Label:       "Keep planning",
				Description: "Stay in plan mode; feedback goes back to the model.",
			},
		},
	}

	answers, err := t.handler.AskQuestions(ctx, []Question{question})
	if err != nil {
		return "", fmt.Errorf("plan review interrupted: %w", err)
	}

	if len(answers) == 0 {
		return "", fmt.Errorf("no answer received for plan review")
	}

	ans := answers[0]

	// Check if approved
	isApproved := false
	if len(ans.Selected) == 1 && ans.Selected[0] == "Approve" && ans.Custom == "" {
		isApproved = true
	}

	if isApproved {
		if t.controller != nil {
			t.controller.SetPlanMode(false)
		}
		return `{"approved": true, "message": "Plan approved — plan mode exited; carry out the plan starting with your next step."}`, nil
	}

	feedback := ans.Custom
	if feedback != "" {
		return fmt.Sprintf("The user chose to keep planning; their feedback: %s", feedback), nil
	}

	return "The user chose to keep planning; revise the plan and present it again.", nil
}
