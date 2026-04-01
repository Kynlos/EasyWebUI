package tools

import (
	"context"
	"encoding/json"
	"fmt"
)

// Tool defines a function that can be called by an LLM
type Tool struct {
	Name        string
	Description string
	Parameters  json.RawMessage // JSON Schema of parameters
	Execute     func(ctx context.Context, args string) (string, error)
}

// Registry manages available tools
type Registry struct {
	tools map[string]Tool
}

func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

func (r *Registry) Register(t Tool) {
	r.tools[t.Name] = t
}

func (r *Registry) Get(name string) (Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

func (r *Registry) GetAll() []Tool {
	var tools []Tool
	for _, t := range r.tools {
		tools = append(tools, t)
	}
	return tools
}

// ExecuteTool runs a tool by name with the given JSON arguments
func (r *Registry) ExecuteTool(ctx context.Context, name string, args string) (string, error) {
	tool, ok := r.Get(name)
	if !ok {
		return "", fmt.Errorf("tool not found: %s", name)
	}
	return tool.Execute(ctx, args)
}

// SetupDefaultTools registers built-in tools
func SetupDefaultTools(registry *Registry) {
	// Register Web Search Tool
	searchTool := NewDuckDuckGoSearch()

	registry.Register(Tool{
		Name:        "web_search",
		Description: "Search the web for current information. Use this when you need up-to-date facts or information outside your training data.",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"query": {
					"type": "string",
					"description": "The search query"
				}
			},
			"required": ["query"]
		}`),
		Execute: func(ctx context.Context, args string) (string, error) {
			var params struct {
				Query string `json:"query"`
			}
			if err := json.Unmarshal([]byte(args), &params); err != nil {
				return "", err
			}
			return searchTool.Search(ctx, params.Query)
		},
	})
}
