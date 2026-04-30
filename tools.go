package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
)

type toolEntry struct {
	def func() responses.ToolUnionParam
	run func(ctx context.Context, argsJSON string) (string, error)
}

var tools = map[string]toolEntry{
	"read_file": {def: readFileDef, run: runReadFile},
}

func toolDefs() []responses.ToolUnionParam {
	defs := make([]responses.ToolUnionParam, 0, len(tools))
	for _, t := range tools {
		defs = append(defs, t.def())
	}
	return defs
}

func processToolCall(ctx context.Context, name, argsJSON string) (string, error) {
	t, ok := tools[name]
	if !ok {
		return "", fmt.Errorf("unknown tool: %s", name)
	}
	return t.run(ctx, argsJSON)
}

type readFileArgs struct {
	Path string `json:"path"`
}

func readFileDef() responses.ToolUnionParam {
	return responses.ToolUnionParam{
		OfFunction: &responses.FunctionToolParam{
			Name:        "read_file",
			Description: openai.String("Reads the contents of a file"),
			Parameters: openai.FunctionParameters{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]string{
						"type":        "string",
						"description": "The path to the file to read",
					},
				},
				"required": []string{"path"},
			},
		},
	}
}

func runReadFile(ctx context.Context, argsJSON string) (string, error) {
	var args readFileArgs
	if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
		return "", fmt.Errorf("failed to parse read_file arguments: %w", err)
	}
	content, err := os.ReadFile(args.Path)
	if err != nil {
		return "", err
	}
	return string(content), nil
}
