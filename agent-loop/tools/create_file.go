package tools

import (
	"encoding/json"
	"os"
)

var CreateFileTool = Tool{
	Name:        "create_file",
	Description: "Create a new file at the specified path with the provided content.",
	InputSchema: map[string]any{
		"type": "object",
		"properties": map[string]any{
			"path": map[string]any{
				"type":        "string",
				"description": "The path to the file to apply the patch to.",
			},
			"content": map[string]any{
				"type":        "string",
				"description": "The content to write to the new file.",
			},
		},
	},
	Function: CreateFile,
}

type CreateFileInput struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

func CreateFile(input json.RawMessage) (string, error) {
	var createFileInput CreateFileInput
	if err := json.Unmarshal(input, &createFileInput); err != nil {
		return "", err
	}

	file, err := os.Create(createFileInput.Path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	if _, err := file.WriteString(createFileInput.Content); err != nil {
		return "", err
	}

	return "File created successfully.", nil
}
