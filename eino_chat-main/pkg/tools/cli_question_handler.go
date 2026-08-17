package tools

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type CLIQuestionHandler struct {
	reader io.Reader
	writer io.Writer
}

func NewCLIQuestionHandler(reader io.Reader, writer io.Writer) *CLIQuestionHandler {
	return &CLIQuestionHandler{
		reader: reader,
		writer: writer,
	}
}

func (h *CLIQuestionHandler) AskQuestions(ctx context.Context, questions []Question) ([]QuestionAnswer, error) {
	answers := make([]QuestionAnswer, 0, len(questions))
	scanner := bufio.NewScanner(h.reader)

	for _, q := range questions {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		fmt.Fprintln(h.writer)
		if q.Header != "" {
			fmt.Fprintf(h.writer, "❓ [%s] %s\n", q.Header, q.Question)
		} else {
			fmt.Fprintf(h.writer, "❓ %s\n", q.Question)
		}

		if len(q.Options) > 0 {
			for i, opt := range q.Options {
				if opt.Description != "" {
					fmt.Fprintf(h.writer, "  %d. %s - %s\n", i+1, opt.Label, opt.Description)
				} else {
					fmt.Fprintf(h.writer, "  %d. %s\n", i+1, opt.Label)
				}
			}
			if q.MultiSelect {
				fmt.Fprintln(h.writer, "Enter option number(s) separated by commas (e.g. 1,2) or type a custom answer:")
			} else {
				fmt.Fprintln(h.writer, "Enter option number or type a custom answer:")
			}
		} else {
			fmt.Fprintln(h.writer, "Enter your answer:")
		}

		fmt.Fprint(h.writer, "Answer > ")

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("user input closed")
		}

		input := strings.TrimSpace(scanner.Text())

		var selected []string
		var custom string

		if len(q.Options) > 0 {
			// Check if input consists of option index/indices
			parts := strings.Split(input, ",")
			validSelection := true
			var chosenLabels []string

			for _, p := range parts {
				pTrimmed := strings.TrimSpace(p)
				num, err := strconv.Atoi(pTrimmed)
				if err != nil || num < 1 || num > len(q.Options) {
					validSelection = false
					break
				}
				chosenLabels = append(chosenLabels, q.Options[num-1].Label)
			}

			if validSelection && len(chosenLabels) > 0 {
				selected = chosenLabels
			} else {
				custom = input
			}
		} else {
			custom = input
		}

		if selected == nil {
			selected = []string{}
		}

		answers = append(answers, QuestionAnswer{
			ID:       q.ID,
			Selected: selected,
			Custom:   custom,
		})
	}

	return answers, nil
}
