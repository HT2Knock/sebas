package main

import (
	"context"
	"fmt"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
)

func RunAssitant(ctx context.Context, cfg config, prompt string) error {
	client := openai.NewClient(
		option.WithAPIKey(cfg.APIKey),
		option.WithBaseURL(cfg.BaseURL),
	)

	params := responses.ResponseNewParams{
		Model: cfg.Model,
		Input: responses.ResponseNewParamsInputUnion{
			OfString: openai.String(prompt),
		},
		Tools: []responses.ToolUnionParam{
			{
				OfFunction: &responses.FunctionToolParam{
					Name:        "read_file",
					Description: openai.String("Reads the contents a file"),
					Parameters: openai.FunctionParameters{
						"type": "object",
						"properties": map[string]any{
							"path": map[string]string{
								"type":        "string",
								"description": "The path to the file to read",
							},
						},
					},
				},
			},
		},
	}

	resp, err := client.Responses.New(ctx, params)
	if err != nil {
		return fmt.Errorf("requested failed: %w", err)
	}

	fmt.Print(resp.OutputText())

	return nil
}

func processToolCall(ctx context.Context, toolCall responses.ResponseFunctionToolCall) (string, error) {
	switch toolCall.Name {
	case "read_file":
		return ReadFile(ctx, []byte(toolCall.Arguments))
	default:
		return "", fmt.Errorf("unknown tool: %s", toolCall.Name)
	}
}
