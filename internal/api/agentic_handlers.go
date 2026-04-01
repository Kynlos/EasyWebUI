package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Kynlos/EasyWebUI/internal/llm"
	"github.com/Kynlos/EasyWebUI/internal/tools"
)

type AgenticTaskRequest struct {
	Task  string `json:"task"`
	Model string `json:"model"`
}

type AgenticTaskResponse struct {
	Result string `json:"result"`
	Error  string `json:"error,omitempty"`
}

func AgenticTaskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req AgenticTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Task == "" {
		http.Error(w, "Task is required", http.StatusBadRequest)
		return
	}

	// For this clone, we'll default to Ollama if no model is specified
	model := req.Model
	if model == "" {
		model = "llama3:latest"
	}

	// Initialize the provider (assuming local Ollama for simplicity in this handler)
	// In a real app, this would fetch the configured provider based on the model name
	provider := llm.NewOllamaProvider("http://localhost:11434")

	// Setup tools and workspace
	workspaceDir := filepath.Join(".", "data", "workspace")
	os.MkdirAll(workspaceDir, 0755)

	registry := tools.NewRegistry()
	tools.SetupAgenticTools(registry, workspaceDir)

	// Initialize Agents
	planner := &llm.Agent{
		Name:         "Planner",
		Role:         llm.RolePlanner,
		SystemPrompt: "You are an expert software architect. Break down the user's task into a clear, logical, step-by-step plan. Do not write code, only the plan.",
		Provider:     provider,
		Model:        model,
	}

	coder := &llm.Agent{
		Name:         "Coder",
		Role:         llm.RoleCoder,
		SystemPrompt: "You are an expert software engineer. Implement the provided plan. You have access to tools to read/write files and execute commands. Use them to write and test your code.",
		Provider:     provider,
		Model:        model,
		Tools:        registry,
	}

	reviewer := &llm.Agent{
		Name:         "Reviewer",
		Role:         llm.RoleReviewer,
		SystemPrompt: "You are a strict code reviewer. Review the provided code against the original task. If it meets all requirements and looks correct, reply ONLY with 'APPROVED'. Otherwise, provide specific feedback on what needs to be fixed.",
		Provider:     provider,
		Model:        model,
	}

	workflow := &llm.AgentWorkflow{
		Planner:  planner,
		Coder:    coder,
		Reviewer: reviewer,
		MaxLoops: 3, // Limit loops to prevent infinite execution
	}

	// Execute the workflow
	result, err := workflow.Execute(r.Context(), req.Task)

	resp := AgenticTaskResponse{
		Result: result,
	}

	if err != nil {
		resp.Error = err.Error()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
