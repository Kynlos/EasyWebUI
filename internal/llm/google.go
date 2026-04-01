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

type GoogleProvider struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

func NewGoogleProvider(baseURL, apiKey string) *GoogleProvider {
	if baseURL == "" {
		baseURL = "https://generativelanguage.googleapis.com/v1beta"
	}
	return &GoogleProvider{
		BaseURL: baseURL,
		APIKey:  apiKey,
		Client:  &http.Client{},
	}
}

type googleMessage struct {
	Role  string `json:"role"`
	Parts []struct {
		Text string `json:"text"`
	} `json:"parts"`
}

type googleRequest struct {
	Contents []googleMessage `json:"contents"`
}

type googleResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func (p *GoogleProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	url := fmt.Sprintf("%s/models/%s:generateContent?key=%s", p.BaseURL, req.Model, p.APIKey)

	var gMessages []googleMessage
	for _, m := range req.Messages {
		role := m.Role
		if role == "assistant" {
			role = "model"
		} else if role == "system" {
			role = "user" // Gemini handles system prompts differently, fallback to user for now
		}

		gMessages = append(gMessages, googleMessage{
			Role: role,
			Parts: []struct {
				Text string `json:"text"`
			}{{Text: m.Content}},
		})
	}

	gReq := googleRequest{
		Contents: gMessages,
	}

	body, err := json.Marshal(gReq)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.Client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("google API error: %s", string(bodyBytes))
	}

	var gResp googleResponse
	if err := json.NewDecoder(resp.Body).Decode(&gResp); err != nil {
		return nil, err
	}

	if len(gResp.Candidates) == 0 || len(gResp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("no content returned from Google")
	}

	return &ChatResponse{
		Model: req.Model,
		Message: Message{
			Role:    "assistant",
			Content: gResp.Candidates[0].Content.Parts[0].Text,
		},
	}, nil
}

func (p *GoogleProvider) ChatStream(ctx context.Context, req ChatRequest) (<-chan ChatResponse, <-chan error) {
	respChan := make(chan ChatResponse)
	errChan := make(chan error, 1)

	go func() {
		defer close(respChan)
		defer close(errChan)

		url := fmt.Sprintf("%s/models/%s:streamGenerateContent?key=%s", p.BaseURL, req.Model, p.APIKey)

		var gMessages []googleMessage
		for _, m := range req.Messages {
			role := m.Role
			if role == "assistant" {
				role = "model"
			} else if role == "system" {
				role = "user"
			}

			gMessages = append(gMessages, googleMessage{
				Role: role,
				Parts: []struct {
					Text string `json:"text"`
				}{{Text: m.Content}},
			})
		}

		gReq := googleRequest{
			Contents: gMessages,
		}

		body, err := json.Marshal(gReq)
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

		resp, err := p.Client.Do(httpReq)
		if err != nil {
			errChan <- err
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			bodyBytes, _ := io.ReadAll(resp.Body)
			errChan <- fmt.Errorf("google API error: %s", string(bodyBytes))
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
			if !strings.HasPrefix(line, "\"text\": \"") {
				continue
			}

			// Very basic parsing for the stream format
			parts := strings.SplitN(line, "\"text\": \"", 2)
			if len(parts) == 2 {
				text := strings.TrimSuffix(parts[1], "\"")
				// Unescape newlines and quotes
				text = strings.ReplaceAll(text, "\\n", "\n")
				text = strings.ReplaceAll(text, "\\\"", "\"")

				chunk := ChatResponse{
					Model: req.Model,
					Message: Message{
						Role:    "assistant",
						Content: text,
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

func (p *GoogleProvider) ListModels(ctx context.Context) ([]string, error) {
	url := fmt.Sprintf("%s/models?key=%s", p.BaseURL, p.APIKey)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.Client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google API error: status %d", resp.StatusCode)
	}

	var result struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	var models []string
	for _, m := range result.Models {
		// Google returns models/gemini-pro, we just want gemini-pro
		name := strings.TrimPrefix(m.Name, "models/")
		models = append(models, name)
	}

	return models, nil
}
