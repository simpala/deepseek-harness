package stream

import (
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/schema"

	"streameino/pkg/history"
	"streameino/pkg/prompts"
	"streameino/pkg/state"
)

type ChatStreamer struct {
	State *state.ChatState
}

type colorState struct {
	inCodeBlock bool
	currentLine strings.Builder
}

var (
	// ANSI codes
	colorReset = "\033[0m"
	colorDim   = "\033[2m"
	// Subtle colors for different elements
	colorHeader = "\033[2;34m" // Dim Blue
	colorList   = "\033[2;32m" // Dim Green
	colorTable  = "\033[2;35m" // Dim Magenta
	colorCode   = "\033[2;33m" // Dim Yellow

	reHeader = regexp.MustCompile(`^(#{1,6}\s)`)
	reList   = regexp.MustCompile(`^(\s*[*+-]\s)`)
	reTable  = regexp.MustCompile(`^(\s*\|)`)
)

func (cs *colorState) colorize(chunk string) {
	for _, r := range chunk {
		if r == '\n' {
			line := cs.currentLine.String()
			cs.processLine(line)
			fmt.Print("\n")
			cs.currentLine.Reset()
			continue
		}
		cs.currentLine.WriteRune(r)

		// If it's a long line and not in a code block, and we can tell it's not a structural element,
		// print it to maintain the "streaming" feel for normal paragraphs.
		if !cs.inCodeBlock && cs.currentLine.Len() > 32 {
			line := cs.currentLine.String()
			if !reHeader.MatchString(line) && !reList.MatchString(line) && !reTable.MatchString(line) && !strings.HasPrefix(strings.TrimSpace(line), "```") {
				fmt.Print(line)
				cs.currentLine.Reset()
			}
		}
	}
}

func (cs *colorState) processLine(line string) {
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "```") {
		cs.inCodeBlock = !cs.inCodeBlock
		fmt.Printf("%s%s%s", colorCode, line, colorReset)
		return
	}

	if cs.inCodeBlock {
		fmt.Printf("%s%s%s", colorCode, line, colorReset)
		return
	}

	if reHeader.MatchString(line) {
		// If the header is just markers (e.g. ####), treat it as a subtle separator
		if strings.Trim(trimmed, "# ") == "" {
			fmt.Printf("%s%s%s", colorDim, strings.Repeat("─", 40), colorReset)
			return
		}
		fmt.Printf("%s%s%s", colorHeader, line, colorReset)
	} else if reList.MatchString(line) {
		fmt.Printf("%s%s%s", colorList, line, colorReset)
	} else if reTable.MatchString(line) {
		fmt.Printf("%s%s%s", colorTable, line, colorReset)
	} else {
		fmt.Print(line)
	}
}

func (cs *colorState) flush() {
	if cs.currentLine.Len() > 0 {
		cs.processLine(cs.currentLine.String())
		cs.currentLine.Reset()
	}
}

func NewChatStreamer(s *state.ChatState) *ChatStreamer {
	return &ChatStreamer{State: s}
}

func (s *ChatStreamer) Process(ctx context.Context, input string, sigs chan os.Signal) error {
	state := s.State

	if state.Agent == nil {
		return fmt.Errorf("agent not initialized")
	}

	// Drain any stale signals from previous turns
	for {
		select {
		case <-sigs:
		default:
			goto drained
		}
	}
drained:

	// Retrieval: search for relevant historical context from archived transactions
	var histCtx string
	if state.HistoryEnabled {
		h, err := history.RetrieveRelevantHistory(input)
		if err == nil && h != "" {
			histCtx = h
		}
	}

	// Prepare payload for the agent
	var messages []*schema.Message

	if histCtx != "" {
		messages = append(messages, &schema.Message{Role: schema.User, Content: histCtx})
	}
	if state.HistoryEnabled {
		messages = append(messages, state.Messages...)
	}
	if len(state.EphemeralMessages) > 0 {
		messages = append(messages, state.EphemeralMessages...)
	}

	// Prepend current timestamp to the user's input to avoid multiple system messages
	// which can cause errors in some model templates (e.g. Qwen).
	timestampPrefix := prompts.InjectTimestamp("Current time:")
	userInputWithTime := fmt.Sprintf("[%s]\n\n%s", timestampPrefix, input)
	currentUserMsg := &schema.Message{Role: schema.User, Content: userInputWithTime}
	messages = append(messages, currentUserMsg)

	// --- CANCELLABLE STREAMING LOGIC ---
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Start a goroutine to listen for Ctrl+C during this turn
	go func() {
		select {
		case <-sigs:
			cancel() // Trigger context cancellation
		case <-streamCtx.Done():
			// Turn finished naturally
		}
	}()

	// Create Agent Runner with the refreshed agent
	runner := adk.NewRunner(streamCtx, adk.RunnerConfig{
		Agent:           state.Agent,
		EnableStreaming: true,
	})

	// Convert schema.Message to adk.Message (which is *schema.Message)
	adkMessages := make([]adk.Message, 0, len(messages))
	for _, m := range messages {
		adkMessages = append(adkMessages, m)
	}

	iter := runner.Run(streamCtx, adkMessages)
	// Some iterators might need closing, though ADK usually handles it via context.
	if closer, ok := any(iter).(io.Closer); ok {
		defer closer.Close()
	}

	fmt.Printf("%s > ", state.ModelName)
	var fullContent, fullReasoning strings.Builder
	var startTime time.Time
	tokenCount := 0
	isThinking := false
	hasFinishedThinking := false
	cs := &colorState{}

loop:
	for {
		event, ok := iter.Next()
		if !ok {
			break loop
		}

		if event.Err != nil {
			if streamCtx.Err() == context.Canceled {
				fmt.Println("\n⏩ Generation stopped by user.")
			} else {
				errMsg := event.Err.Error()
				if strings.Contains(errMsg, "connection refused") {
					fmt.Printf("\n❌ Agent error: connection to local LLM server refused. Is the server running at %s?\n", state.BaseURL)
					fmt.Println("\033[33mNote: If you are running the LLM server in the same terminal, it may have also received the Ctrl+C signal.\033[0m")
				} else {
					fmt.Printf("\nAgent error: %v\n", event.Err)
				}
			}
			break loop
		}

		if event.Output != nil && event.Output.MessageOutput != nil {
			if event.Output.MessageOutput.IsStreaming {
				stream := event.Output.MessageOutput.MessageStream
				for {
					msg, err := stream.Recv()
					if err == io.EOF {
						break
					}
					if err != nil {
						break
					}

					if startTime.IsZero() {
						startTime = time.Now()
					}
					tokenCount++

					// Handle Reasoning
					if msg.ReasoningContent != "" {
						if !isThinking {
							isThinking = true
						}
						fmt.Printf("\033[2m%s\033[0m", msg.ReasoningContent)
						fullReasoning.WriteString(msg.ReasoningContent)
					}

					// Handle Content
					if msg.Content != "" {
						if isThinking && !hasFinishedThinking {
							fmt.Println("\n\n-------------------------")
							hasFinishedThinking = true
							isThinking = false
						}
						cs.colorize(msg.Content)
						fullContent.WriteString(msg.Content)
					}

				}
			} else {
				// Non-streaming message (e.g. tool results or final message)
				msg, err := event.Output.MessageOutput.GetMessage()
				if err == nil {
					if msg.Role == schema.Assistant {
						if startTime.IsZero() {
							startTime = time.Now()
						}
						if msg.Content != "" {
							fullContent.WriteString(msg.Content)
						}
					} else if msg.Role == schema.Tool {
						// Tool results also come as events.
					}
				}
			}
		}
	}

	// Performance stats
	elapsed := time.Since(startTime)
	if startTime.IsZero() {
		elapsed = 0
	}
	tps := 0.0
	if elapsed.Seconds() > 0 {
		tps = float64(tokenCount) / elapsed.Seconds()
	}

	cs.flush()
	fmt.Println()
	fmt.Printf("\033[3m(Speed: %.2f t/s | Tokens: %d | Time: %s)\033[0m\n",
		tps, tokenCount, elapsed.Round(time.Millisecond))

	if streamCtx.Err() != context.Canceled {
		if state.HistoryEnabled {
			state.Messages = append(state.Messages, currentUserMsg)
			assistantMsg := &schema.Message{
				Role:             schema.Assistant,
				Content:          fullContent.String(),
				ReasoningContent: fullReasoning.String(),
			}
			// Only append if there's at least some content or reasoning, or if the model attempted a tool call
			if assistantMsg.Content != "" || assistantMsg.ReasoningContent != "" || len(assistantMsg.ToolCalls) > 0 {
				state.Messages = append(state.Messages, assistantMsg)
			}

			if len(state.Messages) > 6 {
				oldUser := state.Messages[0]
				oldAssistant := state.Messages[1]
				history.ArchiveTransaction(oldUser, oldAssistant)
				state.Messages = state.Messages[2:]
			}
		} else {
			state.Messages = nil
		}
	}

	state.EphemeralMessages = nil
	return nil
}
