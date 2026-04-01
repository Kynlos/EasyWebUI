package llm

import (
	"context"
)

// Message represents a single chat message
type Message struct {
	Role    string `json:"role"` // "system", "user", "assistant"
	Content string `json:"content"`
}

// ChatRequest represents a request to an LLM provider
type ChatRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

// ChatResponse represents a response from an LLM provider
type ChatResponse struct {
	Model   string  `json:"model"`
	Message Message `json:"message"`
}

// Provider defines the interface that all LLM providers must implement
type Provider interface {
	// Chat sends a request and returns the full response
	Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)

	// ChatStream sends a request and streams the response back via a channel
	ChatStream(ctx context.Context, req ChatRequest) (<-chan ChatResponse, <-chan error)

	// ListModels returns a list of available models for this provider
	ListModels(ctx context.Context) ([]string, error)
}
