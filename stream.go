package main

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
)

const maxToolRounds = 10

func runStream(ctx context.Context, cfg config, history []*message, tools []responses.ToolUnionParam, ch chan<- streamEvent) {
	defer close(ch)

	client := openai.NewClient(
		option.WithAPIKey(cfg.APIKey),
		option.WithBaseURL(cfg.BaseURL),
	)

	currentHistory := make([]*message, len(history))
	copy(currentHistory, history)

	for round := 0; round < maxToolRounds; round++ {
		input := buildInput(currentHistory)

		params := responses.ResponseNewParams{
			Model: cfg.Model,
			Input: responses.ResponseNewParamsInputUnion{
				OfInputItemList: input,
			},
			Tools:             tools,
			ParallelToolCalls: openai.Bool(false),
		}

		stream := client.Responses.NewStreaming(ctx, params)

		var textBuilder strings.Builder
		var completedResp *responses.Response

		for stream.Next() {
			event := stream.Current()
			switch event.Type {
			case "response.output_text.delta":
				textBuilder.WriteString(event.Delta)
				ch <- streamEvent{typ: eventText, text: textBuilder.String()}
			case "response.completed":
				completedResp = &event.Response
			case "response.failed":
				ch <- streamEvent{typ: eventError, err: fmt.Errorf("response failed: %s", event.Message)}
				return
			case "response.incomplete":
				ch <- streamEvent{typ: eventError, err: fmt.Errorf("response incomplete")}
				return
			}
		}

		if err := stream.Err(); err != nil {
			ch <- streamEvent{typ: eventError, err: fmt.Errorf("stream error: %w", err)}
			return
		}

		if completedResp == nil {
			ch <- streamEvent{typ: eventError, err: fmt.Errorf("no completed response")}
			return
		}

		var toolCalls []struct {
			callID    string
			name      string
			arguments string
		}

		for _, item := range completedResp.Output {
			if item.Type == "function_call" {
				toolCalls = append(toolCalls, struct {
					callID    string
					name      string
					arguments string
				}{
					callID:    item.CallID,
					name:      item.Name,
					arguments: item.Arguments,
				})
			}
		}

		if len(toolCalls) > 0 {
			text := textBuilder.String()
			if text != "" {
				currentHistory = append(currentHistory, &message{
					Role:    msgAssistant,
					Content: text,
				})
				ch <- streamEvent{typ: eventTextDone, text: text}
			}

			for _, tc := range toolCalls {
				ch <- streamEvent{
					typ:        eventToolCall,
					toolCallID: tc.callID,
					toolName:   tc.name,
					toolArgs:   tc.arguments,
				}

				result, err := processToolCall(ctx, tc.name, tc.arguments)
				if err != nil {
					result = fmt.Sprintf("Error: %v", err)
				}

				ch <- streamEvent{
					typ:        eventToolResult,
					toolCallID: tc.callID,
					toolName:   tc.name,
					toolArgs:   tc.arguments,
					toolResult: result,
				}

				currentHistory = append(currentHistory, &message{
					Role:       msgToolCall,
					ToolCallID: tc.callID,
					ToolName:   tc.name,
					ToolArgs:   tc.arguments,
				})
				currentHistory = append(currentHistory, &message{
					Role:       msgToolResult,
					ToolCallID: tc.callID,
					Content:    result,
				})
			}

			continue
		}

		text := textBuilder.String()
		currentHistory = append(currentHistory, &message{
			Role:    msgAssistant,
			Content: text,
		})
		ch <- streamEvent{typ: eventDone, history: currentHistory, text: text}
		return
	}

	ch <- streamEvent{typ: eventError, err: fmt.Errorf("reached maximum tool call rounds (%d)", maxToolRounds)}
}

func startStreamCmd(cfg config, history []*message) tea.Cmd {
	ch := make(chan streamEvent)
	go runStream(context.Background(), cfg, history, toolDefs(), ch)
	return func() tea.Msg {
		return startStreamMsg{ch: ch}
	}
}

func waitForStreamEvent(ch chan streamEvent) tea.Cmd {
	return func() tea.Msg {
		evt, ok := <-ch
		if !ok {
			return nil
		}
		return streamEventMsg{event: evt}
	}
}
