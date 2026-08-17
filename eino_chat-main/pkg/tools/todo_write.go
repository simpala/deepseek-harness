package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

type TodoItem struct {
	Content string `json:"content"`
	Status  string `json:"status"` // pending | in_progress | completed
}

type TodoStore struct {
	mu                      sync.RWMutex
	items                   []TodoItem
	allowParallelInProgress bool
	onUpdate                func()
}

func NewTodoStore(allowParallel bool) *TodoStore {
	return &TodoStore{
		items:                   make([]TodoItem, 0),
		allowParallelInProgress: allowParallel,
	}
}

func (s *TodoStore) SetOnUpdate(fn func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onUpdate = fn
}

func (s *TodoStore) SetItems(items []TodoItem) {
	s.mu.Lock()
	s.items = items
	onUpdate := s.onUpdate
	s.mu.Unlock()

	if onUpdate != nil {
		onUpdate()
	}
}

func (s *TodoStore) GetItems() []TodoItem {
	s.mu.RLock()
	defer s.mu.RUnlock()
	res := make([]TodoItem, len(s.items))
	copy(res, s.items)
	return res
}

func (s *TodoStore) FormatTaskList() string {
	items := s.GetItems()
	if len(items) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("\n### Current Task List\n")
	for _, item := range items {
		sb.WriteString(fmt.Sprintf("- [%s] %s\n", item.Status, item.Content))
	}
	return sb.String()
}

type TodoWriteTool struct {
	store *TodoStore
}

func NewTodoWriteTool(store *TodoStore) *TodoWriteTool {
	return &TodoWriteTool{store: store}
}

const (
	todoDescHead     = "Record and update a structured task list for the current work. Send the ENTIRE list every call — it REPLACES the previous list (there are no partial updates, no per-item edits). Use it to plan multi-step work and show progress: add one todo per concrete step before you start. "
	todoDescSingle   = "Keep AT MOST ONE todo `in_progress` at a time; while work remains, exactly one active task should be `in_progress`. "
	todoDescParallel = "Mark every todo being actively worked on `in_progress` — several at once when work genuinely runs in parallel (e.g. concurrent subagents or background commands), one for sequential work; while work remains, at least one task should be `in_progress`. "
	todoDescTail     = "Mark a todo `completed` the moment it is done (do not batch completions), and allow no `in_progress` item only once all work is complete. Skip the list for trivial single-step tasks. Statuses: `pending` (not started), `in_progress` (being worked on now), `completed` (finished)."
)

func (t *TodoWriteTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	desc := todoDescHead
	if t.store.allowParallelInProgress {
		desc += todoDescParallel
	} else {
		desc += todoDescSingle
	}
	desc += todoDescTail

	return &schema.ToolInfo{
		Name: "todo_write",
		Desc: desc,
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"todos": {
				Type:     schema.Array,
				Desc:     "The COMPLETE task list, replacing any previous list.",
				Required: true,
				ElemInfo: &schema.ParameterInfo{
					Type: schema.Object,
					SubParams: map[string]*schema.ParameterInfo{
						"content": {
							Type:     schema.String,
							Desc:     "What the task is — a short imperative line.",
							Required: true,
						},
						"status": {
							Type:     schema.String,
							Desc:     "pending (not started) | in_progress (now) | completed (done).",
							Required: true,
						},
					},
				},
			},
		}),
	}, nil
}

type todoWriteArgs struct {
	Todos []TodoItem `json:"todos"`
}

func (t *TodoWriteTool) InvokableRun(ctx context.Context, argsJSON string, opts ...tool.Option) (string, error) {
	var args todoWriteArgs
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return "", fmt.Errorf("invalid json arguments: %w", err)
	}

	seen := make(map[string]bool)
	validated := make([]TodoItem, 0, len(args.Todos))
	inProgressCount := 0
	pendingCount := 0
	completedCount := 0

	for _, item := range args.Todos {
		content := strings.TrimSpace(item.Content)
		if content == "" {
			return "", fmt.Errorf("invalid todo: content must be a non-empty string")
		}
		if seen[content] {
			return "", fmt.Errorf("invalid todos: duplicate content %q", content)
		}
		seen[content] = true

		switch item.Status {
		case "pending":
			pendingCount++
		case "in_progress":
			inProgressCount++
		case "completed":
			completedCount++
		default:
			return "", fmt.Errorf("invalid todo status %q: must be pending, in_progress, or completed", item.Status)
		}

		validated = append(validated, TodoItem{
			Content: content,
			Status:  item.Status,
		})
	}

	if !t.store.allowParallelInProgress && inProgressCount > 1 {
		return "", fmt.Errorf("invalid todos: at most one task may be in_progress (got %d)", inProgressCount)
	}

	t.store.SetItems(validated)

	return fmt.Sprintf("Updated todo list: %d pending, %d in progress, %d completed.",
		pendingCount, inProgressCount, completedCount), nil
}
