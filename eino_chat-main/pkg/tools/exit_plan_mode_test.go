package tools

import (
	"bytes"
	"context"
	"testing"
)

type mockPlanController struct {
	active bool
}

func (m *mockPlanController) IsPlanMode() bool {
	return m.active
}

func (m *mockPlanController) SetPlanMode(active bool) {
	m.active = active
}

func TestExitPlanModeTool(t *testing.T) {
	ctx := context.Background()

	t.Run("rejected when not in plan mode", func(t *testing.T) {
		ctrl := &mockPlanController{active: false}
		tool := NewExitPlanModeTool(ctrl, nil)
		_, err := tool.InvokableRun(ctx, `{"plan": "# My Plan\n1. Step 1"}`)
		if err == nil {
			t.Fatal("expected error when not in plan mode")
		}
	})

	t.Run("rejected when plan has no heading", func(t *testing.T) {
		ctrl := &mockPlanController{active: true}
		tool := NewExitPlanModeTool(ctrl, nil)
		_, err := tool.InvokableRun(ctx, `{"plan": "No heading here"}`)
		if err == nil {
			t.Fatal("expected error when plan has no # heading")
		}
	})

	t.Run("approved plan exits plan mode", func(t *testing.T) {
		ctrl := &mockPlanController{active: true}
		stdin := bytes.NewBufferString("1\n") // Option 1: Approve
		stdout := &bytes.Buffer{}
		handler := NewCLIQuestionHandler(stdin, stdout)
		tool := NewExitPlanModeTool(ctrl, handler)

		out, err := tool.InvokableRun(ctx, `{"plan": "# Great Plan\n- Do step A"}`)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ctrl.IsPlanMode() {
			t.Errorf("expected plan mode to be false after approval")
		}
		if out == "" {
			t.Errorf("expected non-empty tool output")
		}
	})

	t.Run("keep planning returns feedback and stays in plan mode", func(t *testing.T) {
		ctrl := &mockPlanController{active: true}
		stdin := bytes.NewBufferString("Please add tests first\n") // Custom free-text feedback
		stdout := &bytes.Buffer{}
		handler := NewCLIQuestionHandler(stdin, stdout)
		tool := NewExitPlanModeTool(ctrl, handler)

		out, err := tool.InvokableRun(ctx, `{"plan": "# Draft Plan\n- Do step B"}`)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !ctrl.IsPlanMode() {
			t.Errorf("expected plan mode to remain true")
		}
		if out != "The user chose to keep planning; their feedback: Please add tests first" {
			t.Errorf("unexpected output: %s", out)
		}
	})
}
