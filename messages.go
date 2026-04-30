package main

import (
	"github.com/openai/openai-go/v3/responses"
)

type msgRole string

const (
	msgUser       msgRole = "user"
	msgAssistant  msgRole = "assistant"
	msgToolCall   msgRole = "tool_call"
	msgToolResult msgRole = "tool_result"
)

type message struct {
	Role       msgRole
	Content    string
	Rendered   string
	ToolCallID string
	ToolName   string
	ToolArgs   string
}

func buildInput(history []*message) responses.ResponseInputParam {
	input := make(responses.ResponseInputParam, 0, len(history))
	for _, msg := range history {
		switch msg.Role {
		case msgUser:
			input = append(input, responses.ResponseInputItemParamOfMessage(msg.Content, responses.EasyInputMessageRoleUser))
		case msgAssistant:
			if msg.Content != "" {
				input = append(input, responses.ResponseInputItemParamOfMessage(msg.Content, responses.EasyInputMessageRoleAssistant))
			}
		case msgToolCall:
			input = append(input, responses.ResponseInputItemParamOfFunctionCall(msg.ToolArgs, msg.ToolCallID, msg.ToolName))
		case msgToolResult:
			input = append(input, responses.ResponseInputItemParamOfFunctionCallOutput(msg.ToolCallID, msg.Content))
		}
	}
	return input
}
