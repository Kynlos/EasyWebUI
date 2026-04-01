package plugins

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// PythonRPCPlugin represents a connection to an external Python runner
type PythonRPCPlugin struct {
	Name    string
	BaseURL string
	Client  *http.Client
}

func NewPythonRPCPlugin(name, baseURL string) *PythonRPCPlugin {
	return &PythonRPCPlugin{
		Name:    name,
		BaseURL: baseURL,
		Client:  &http.Client{},
	}
}

// ExecuteFunction calls a function on the external Python runner via HTTP JSON-RPC
func (p *PythonRPCPlugin) ExecuteFunction(ctx context.Context, funcName string, args map[string]interface{}) (interface{}, error) {
	url := fmt.Sprintf("%s/execute", p.BaseURL)

	reqBody := map[string]interface{}{
		"plugin":   p.Name,
		"function": funcName,
		"args":     args,
	}

	body, err := json.Marshal(reqBody)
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
		return nil, fmt.Errorf("failed to call python runner: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("python runner returned status: %d", resp.StatusCode)
	}

	var result struct {
		Result interface{} `json:"result"`
		Error  string      `json:"error,omitempty"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if result.Error != "" {
		return nil, fmt.Errorf("python plugin error: %s", result.Error)
	}

	return result.Result, nil
}
