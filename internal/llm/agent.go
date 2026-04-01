package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/Kynlos/EasyWebUI/internal/tools"
)

// AgentRole defines the persona and responsibilities of an agent
type AgentRole string

const (
	RolePlanner  AgentRole = "planner"
	RoleCoder    AgentRole = "coder"
	RoleReviewer AgentRole = "reviewer"
)

// Agent represents a specialized LLM instance
type Agent struct {
	Name         string
	Role         AgentRole
	SystemPrompt string
	Provider     Provider
	Model        string
	Tools        *tools.Registry
}

// AgentWorkflow manages the interaction between multiple agents
type AgentWorkflow struct {
	Planner  *Agent
	Coder    *Agent
	Reviewer *Agent
	MaxLoops int
}

// Execute runs the agentic workflow for a given task
func (w *AgentWorkflow) Execute(ctx context.Context, task string) (string, error) {
	log.Printf("Starting Agentic Workflow for task: %s", task)

	// 1. Planning Phase
	plan, err := w.runAgent(ctx, w.Planner, fmt.Sprintf("Create a detailed step-by-step plan to accomplish this task: %s", task))
	if err != nil {
		return "", fmt.Errorf("planning failed: %w", err)
	}
	log.Printf("Plan generated:\n%s", plan)

	// 2. Execution & Refinement Loop
	currentCodeState := ""
	for i := 0; i < w.MaxLoops; i++ {
		log.Printf("--- Iteration %d ---", i+1)

		// Coder implements the plan
		coderPrompt := fmt.Sprintf("Here is the plan:\n%s\n\nHere is the current state (if any):\n%s\n\nPlease implement the next steps. Use the provided tools to read/write files and execute commands to test your code.", plan, currentCodeState)
		codeResult, err := w.runAgentWithTools(ctx, w.Coder, coderPrompt)
		if err != nil {
			return "", fmt.Errorf("coding failed: %w", err)
		}
		currentCodeState = codeResult

		// Reviewer checks the work
		reviewerPrompt := fmt.Sprintf("Review the following work against the original task: '%s'.\n\nWork done:\n%s\n\nIf the task is complete and correct, reply with 'APPROVED'. Otherwise, provide specific feedback on what needs to be fixed.", task, currentCodeState)
		review, err := w.runAgent(ctx, w.Reviewer, reviewerPrompt)
		if err != nil {
			return "", fmt.Errorf("review failed: %w", err)
		}

		log.Printf("Reviewer feedback: %s", review)

		if review == "APPROVED" || review == "'APPROVED'" || review == "\"APPROVED\"" {
			log.Println("Workflow completed successfully.")
			return currentCodeState, nil
		}

		// If not approved, the feedback becomes part of the state for the next iteration
		currentCodeState += fmt.Sprintf("\n\nReviewer Feedback to address:\n%s", review)
	}

	return "", fmt.Errorf("workflow failed to complete within %d iterations. Last state: %s", w.MaxLoops, currentCodeState)
}

// runAgent executes a simple prompt against an agent without tools
func (w *AgentWorkflow) runAgent(ctx context.Context, agent *Agent, prompt string) (string, error) {
	req := ChatRequest{
		Model: agent.Model,
		Messages: []Message{
			{Role: "system", Content: agent.SystemPrompt},
			{Role: "user", Content: prompt},
		},
	}

	resp, err := agent.Provider.Chat(ctx, req)
	if err != nil {
		return "", err
	}
	return resp.Message.Content, nil
}

// runAgentWithTools executes a prompt and allows the agent to call tools in a loop
func (w *AgentWorkflow) runAgentWithTools(ctx context.Context, agent *Agent, prompt string) (string, error) {
	messages := []Message{
		{Role: "system", Content: agent.SystemPrompt + "\n\nYou have access to tools. To use a tool, output a JSON block like this:\n```json\n{\n  \"tool\": \"tool_name\",\n  \"args\": {\"param1\": \"value1\"}\n}\n```\nWait for the tool result before continuing."},
		{Role: "user", Content: prompt},
	}

	// Simple tool loop (max 5 tool calls per turn to prevent infinite loops)
	for i := 0; i < 5; i++ {
		req := ChatRequest{
			Model:    agent.Model,
			Messages: messages,
		}

		resp, err := agent.Provider.Chat(ctx, req)
		if err != nil {
			return "", err
		}

		content := resp.Message.Content
		messages = append(messages, resp.Message)

		// Very basic parsing to detect tool calls in the response
		// In a real implementation, we'd use the provider's native function calling API (e.g., OpenAI's tools array)
		toolCall, found := extractToolCall(content)
		if !found {
			// No tool called, agent is done with this turn
			return content, nil
		}

		log.Printf("Agent %s calling tool: %s", agent.Name, toolCall.Name)

		// Execute the tool
		argsJSON, _ := json.Marshal(toolCall.Args)
		result, err := agent.Tools.ExecuteTool(ctx, toolCall.Name, string(argsJSON))

		toolResultMsg := ""
		if err != nil {
			toolResultMsg = fmt.Sprintf("Tool execution failed: %v", err)
		} else {
			toolResultMsg = fmt.Sprintf("Tool result:\n%s", result)
		}

		log.Printf("Tool result: %s", toolResultMsg)

		// Add tool result to history and loop
		messages = append(messages, Message{
			Role:    "user", // Or "tool" if the provider supports it
			Content: toolResultMsg,
		})
	}

	return "", fmt.Errorf("agent exceeded maximum tool calls")
}

type parsedToolCall struct {
	Name string                 `json:"tool"`
	Args map[string]interface{} `json:"args"`
}

// extractToolCall is a naive parser to find JSON tool calls in markdown blocks
func extractToolCall(content string) (parsedToolCall, bool) {
	start := strings.Index(content, "```json")
	if start == -1 {
		return parsedToolCall{}, false
	}
	start += 7

	end := strings.Index(content[start:], "```")
	if end == -1 {
		return parsedToolCall{}, false
	}
	end += start

	jsonStr := content[start:end]

	var call parsedToolCall
	if err := json.Unmarshal([]byte(jsonStr), &call); err != nil {
		return parsedToolCall{}, false
	}

	if call.Name == "" {
		return parsedToolCall{}, false
	}

	return call, true
}
