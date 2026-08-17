package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestAskUserQuestionTool(t *testing.T) {
	ctx := context.Background()

	t.Run("number selection", func(t *testing.T) {
		stdin := bytes.NewBufferString("1\n")
		stdout := &bytes.Buffer{}
		handler := NewCLIQuestionHandler(stdin, stdout)
		tool := NewAskUserQuestionTool(handler)

		input := `{
			"questions": [{
				"id": "q1",
				"header": "Confirm",
				"question": "Which option?",
				"options": [
					{"label": "Option A", "description": "Desc A"},
					{"label": "Option B", "description": "Desc B"}
				]
			}]
		}`

		out, err := tool.InvokableRun(ctx, input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		var res askUserQuestionResult
		if err := json.Unmarshal([]byte(out), &res); err != nil {
			t.Fatalf("failed to unmarshal result: %v", err)
		}

		if len(res.Answers) != 1 {
			t.Fatalf("expected 1 answer, got %d", len(res.Answers))
		}
		ans := res.Answers[0]
		if ans.ID != "q1" {
			t.Errorf("expected id q1, got %s", ans.ID)
		}
		if len(ans.Selected) != 1 || ans.Selected[0] != "Option A" {
			t.Errorf("expected selected Option A, got %v", ans.Selected)
		}
		if ans.Custom != "" {
			t.Errorf("expected empty custom, got %s", ans.Custom)
		}
	})

	t.Run("free text selection", func(t *testing.T) {
		stdin := bytes.NewBufferString("My custom feedback\n")
		stdout := &bytes.Buffer{}
		handler := NewCLIQuestionHandler(stdin, stdout)
		tool := NewAskUserQuestionTool(handler)

		input := `{
			"questions": [{
				"id": "q1",
				"question": "What is your feedback?",
				"options": [
					{"label": "Option A"}
				]
			}]
		}`

		out, err := tool.InvokableRun(ctx, input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		var res askUserQuestionResult
		if err := json.Unmarshal([]byte(out), &res); err != nil {
			t.Fatalf("failed to unmarshal result: %v", err)
		}

		ans := res.Answers[0]
		if ans.Custom != "My custom feedback" {
			t.Errorf("expected custom 'My custom feedback', got %s", ans.Custom)
		}
	})

	t.Run("multi select numbers", func(t *testing.T) {
		stdin := bytes.NewBufferString("1,2\n")
		stdout := &bytes.Buffer{}
		handler := NewCLIQuestionHandler(stdin, stdout)
		tool := NewAskUserQuestionTool(handler)

		input := `{
			"questions": [{
				"id": "q1",
				"question": "Select all that apply",
				"multi_select": true,
				"options": [
					{"label": "Opt 1"},
					{"label": "Opt 2"},
					{"label": "Opt 3"}
				]
			}]
		}`

		out, err := tool.InvokableRun(ctx, input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		var res askUserQuestionResult
		json.Unmarshal([]byte(out), &res)
		ans := res.Answers[0]
		if len(ans.Selected) != 2 || ans.Selected[0] != "Opt 1" || ans.Selected[1] != "Opt 2" {
			t.Errorf("expected [Opt 1, Opt 2], got %v", ans.Selected)
		}
	})
}
