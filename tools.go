package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
)

type ReadFileArgs struct {
	Path string `json:"path"`
}

func ReadFile(ctx context.Context, args []byte) (string, error) {
	var readFileArgs ReadFileArgs
	if err := json.Unmarshal(args, &readFileArgs); err != nil {
		return "", fmt.Errorf("failed to parse read_file arguments: %w", err)
	}

	content, err := os.ReadFile(readFileArgs.Path)
	if err != nil {
		return "", nil
	}

	return string(content), nil
}
