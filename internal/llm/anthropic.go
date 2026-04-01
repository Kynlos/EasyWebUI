package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type AnthropicProvider struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

func NewAnthropicProvider(baseURL, apiKey string) *AnthropicProvider {
	if baseURL == "" {
		baseURL = "https://api.anthropic.com/v1"
	}
	return &AnthropicProvider{
		BaseURL: baseURL,
		APIKey:  apiKey,
		Client:  &http.Client{},
	}
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	Messages  []anthropicMessage `json:"messages"`
	MaxTokens int                `json:"max_tokens"`
	Stream    bool               `json:"stream"`
}

type anthropicResponse struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

type anthropicStreamEvent struct {
	Type  string `json:"type"`
	Delta struct {
		Text string `json:"text"`
	} `json:"delta"`
}

func (p *AnthropicProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	url := fmt.Sprintf("%s/messages", p.BaseURL)

	var antMessages []anthropicMessage
	for _, m := range req.Messages {
		// Anthropic doesn't support 'system' role in the messages array directly in the same way,
		// but for simplicity in this clone, we map it to user or handle it via a separate system parameter if needed.
		// Here we just map it directly for basic compatibility.
		role := m.Role
		if role == "system" {
			role = "user" // Fallback
		}
		antMessages = append(antMessages, anthropicMessage{
			Role:    role,
			Content: m.Content,
		})
	}

	antReq := anthropicRequest{
		Model:     req.Model,
		Messages:  antMessages,
		MaxTokens: 4096, // Required by Anthropic
		Stream:    false,
	}

	body, err := json.Marshal(antReq)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", p.APIKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	resp, err := p.Client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("anthropic API error: %s", string(bodyBytes))
	}

	var antResp anthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&antResp); err != nil {
		return nil, err
	}

	if len(antResp.Content) == 0 {
		return nil, fmt.Errorf("no content returned from Anthropic")
	}

	return &ChatResponse{
		Model: req.Model,
		Message: Message{
			Role:    "assistant",
			Content: antResp.Content[0].Text,
		},
	}, nil
}

func (p *AnthropicProvider) ChatStream(ctx context.Context, req ChatRequest) (<-chan ChatResponse, <-chan error) {
	respChan := make(chan ChatResponse)
	errChan := make(chan error, 1)

	go func() {
		defer close(respChan)
		defer close(errChan)

		url := fmt.Sprintf("%s/messages", p.BaseURL)

		var antMessages []anthropicMessage
		for _, m := range req.Messages {
			role := m.Role
			if role == "system" {
				role = "user"
			}
			antMessages = append(antMessages, anthropicMessage{
				Role:    role,
				Content: m.Content,
			})
		}

		antReq := anthropicRequest{
			Model:     req.Model,
			Messages:  antMessages,
			MaxTokens: 4096,
			Stream:    true,
		}

		body, err := json.Marshal(antReq)
		if err != nil {
			errChan <- err
			return
		}

		httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
		if err != nil {
			errChan <- err
			return
		}
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("x-api-key", p.APIKey)
		httpReq.Header.Set("anthropic-version", "2023-06-01")

		resp, err := p.Client.Do(httpReq)
		if err != nil {
			errChan <- err
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			bodyBytes, _ := io.ReadAll(resp.Body)
			errChan <- fmt.Errorf("anthropic API error: %s", string(bodyBytes))
			return
		}

		reader := bufio.NewReader(resp.Body)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					break
				}
				errChan <- err
				return
			}

			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "data: ") {
				continue
			}

			data := strings.TrimPrefix(line, "data: ")
			if data == "[DONE]" {
				break
			}

			var event anthropicStreamEvent
			if err := json.Unmarshal([]byte(data), &event); err != nil {
				continue // Ignore parsing errors for non-content events
			}

			if event.Type == "content_block_delta" {
				chunk := ChatResponse{
					Model: req.Model,
					Message: Message{
						Role:    "assistant",
						Content: event.Delta.Text,
					},
				}

				select {
				case <-ctx.Done():
					errChan <- ctx.Err()
					return
				case respChan <- chunk:
				}
			}
		}
	}()

	return respChan, errChan
}

func (p *AnthropicProvider) ListModels(ctx context.Context) ([]string, error) {
	// Anthropic doesn't have a standard /models endpoint like OpenAI.
	// We return a hardcoded list of common models for now.
	return []string{
		"claude-3-opus-20240229",
		"claude-3-sonnet-20240229",
		"claude-3-haiku-20240307",
	}, nil
}
