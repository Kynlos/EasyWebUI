package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// SetupAgenticTools registers tools for coding workflows
func SetupAgenticTools(registry *Registry, workspaceDir string) {
	// Ensure workspace exists
	os.MkdirAll(workspaceDir, 0755)

	// 1. Read File Tool
	registry.Register(Tool{
		Name:        "read_file",
		Description: "Read the contents of a file in the workspace.",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"path": {
					"type": "string",
					"description": "Path to the file relative to the workspace"
				}
			},
			"required": ["path"]
		}`),
		Execute: func(ctx context.Context, args string) (string, error) {
			var params struct {
				Path string `json:"path"`
			}
			if err := json.Unmarshal([]byte(args), &params); err != nil {
				return "", err
			}

			fullPath := filepath.Join(workspaceDir, params.Path)
			// Basic security check to prevent directory traversal
			if !strings.HasPrefix(filepath.Clean(fullPath), filepath.Clean(workspaceDir)) {
				return "", fmt.Errorf("access denied: path outside workspace")
			}

			content, err := os.ReadFile(fullPath)
			if err != nil {
				return "", err
			}
			return string(content), nil
		},
	})

	// 2. Write File Tool
	registry.Register(Tool{
		Name:        "write_file",
		Description: "Write content to a file in the workspace. Creates directories if needed.",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"path": {
					"type": "string",
					"description": "Path to the file relative to the workspace"
				},
				"content": {
					"type": "string",
					"description": "The content to write"
				}
			},
			"required": ["path", "content"]
		}`),
		Execute: func(ctx context.Context, args string) (string, error) {
			var params struct {
				Path    string `json:"path"`
				Content string `json:"content"`
			}
			if err := json.Unmarshal([]byte(args), &params); err != nil {
				return "", err
			}

			fullPath := filepath.Join(workspaceDir, params.Path)
			if !strings.HasPrefix(filepath.Clean(fullPath), filepath.Clean(workspaceDir)) {
				return "", fmt.Errorf("access denied: path outside workspace")
			}

			if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
				return "", err
			}

			if err := os.WriteFile(fullPath, []byte(params.Content), 0644); err != nil {
				return "", err
			}
			return fmt.Sprintf("Successfully wrote to %s", params.Path), nil
		},
	})

	// 3. Execute Command Tool
	registry.Register(Tool{
		Name:        "execute_command",
		Description: "Execute a shell command in the workspace. Use this to run tests, linters, or build scripts.",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"command": {
					"type": "string",
					"description": "The shell command to execute"
				}
			},
			"required": ["command"]
		}`),
		Execute: func(ctx context.Context, args string) (string, error) {
			var params struct {
				Command string `json:"command"`
			}
			if err := json.Unmarshal([]byte(args), &params); err != nil {
				return "", err
			}

			// Note: In a real production app, this needs strict sandboxing (e.g., Docker, gVisor)
			// For this local clone, we execute it directly in the workspace directory.
			cmd := exec.CommandContext(ctx, "sh", "-c", params.Command)
			cmd.Dir = workspaceDir

			output, err := cmd.CombinedOutput()
			if err != nil {
				return fmt.Sprintf("Command failed with error: %v\nOutput:\n%s", err, string(output)), nil
			}

			return string(output), nil
		},
	})
}
