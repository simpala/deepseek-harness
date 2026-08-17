package tools

import (
	"context"
	"testing"
)

func TestTodoWriteTool(t *testing.T) {
	ctx := context.Background()
	store := NewTodoStore(false)
	tool := NewTodoWriteTool(store)

	t.Run("valid todo write single in_progress", func(t *testing.T) {
		input := `{"todos": [{"content": "Task 1", "status": "in_progress"}, {"content": "Task 2", "status": "pending"}]}`
		out, err := tool.InvokableRun(ctx, input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if out != "Updated todo list: 1 pending, 1 in progress, 0 completed." {
			t.Errorf("unexpected output: %s", out)
		}
		items := store.GetItems()
		if len(items) != 2 {
			t.Fatalf("expected 2 items, got %d", len(items))
		}
		formatted := store.FormatTaskList()
		expectedFormatted := "\n### Current Task List\n- [in_progress] Task 1\n- [pending] Task 2\n"
		if formatted != expectedFormatted {
			t.Errorf("expected formatted list:\n%s\ngot:\n%s", expectedFormatted, formatted)
		}
	})

	t.Run("empty content rejected", func(t *testing.T) {
		input := `{"todos": [{"content": "   ", "status": "pending"}]}`
		_, err := tool.InvokableRun(ctx, input)
		if err == nil {
			t.Fatal("expected error for empty content")
		}
	})

	t.Run("duplicate content rejected", func(t *testing.T) {
		input := `{"todos": [{"content": "Same", "status": "pending"}, {"content": "Same", "status": "completed"}]}`
		_, err := tool.InvokableRun(ctx, input)
		if err == nil {
			t.Fatal("expected error for duplicate content")
		}
	})

	t.Run("multiple in_progress rejected when parallel is false", func(t *testing.T) {
		input := `{"todos": [{"content": "T1", "status": "in_progress"}, {"content": "T2", "status": "in_progress"}]}`
		_, err := tool.InvokableRun(ctx, input)
		if err == nil {
			t.Fatal("expected error for multiple in_progress items")
		}
	})

	t.Run("multiple in_progress allowed when parallel is true", func(t *testing.T) {
		pStore := NewTodoStore(true)
		pTool := NewTodoWriteTool(pStore)
		input := `{"todos": [{"content": "T1", "status": "in_progress"}, {"content": "T2", "status": "in_progress"}]}`
		out, err := pTool.InvokableRun(ctx, input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if out != "Updated todo list: 0 pending, 2 in progress, 0 completed." {
			t.Errorf("unexpected output: %s", out)
		}
	})
}
