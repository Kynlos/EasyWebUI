# Agentic Workflows

EasyWebUI features a powerful, autonomous Agentic Coding Workflow that allows the LLM to act as a full software development team.

## How it Works

When you enable "Agentic Mode" in the chat interface, your prompt is sent to a multi-agent system instead of a single LLM.

The workflow consists of three specialized agents:

1.  **The Planner**: Analyzes your request and breaks it down into a logical, step-by-step implementation plan.
2.  **The Coder**: Takes the plan and writes the code. Crucially, the Coder has access to **Tools**:
    *   `read_file`: Can read existing files in the workspace.
    *   `write_file`: Can create or modify files.
    *   `execute_command`: Can run shell commands (e.g., `npm run build`, `go test`) to verify the code works.
3.  **The Reviewer**: Inspects the Coder's work against the original request. If it finds errors or missing requirements, it sends feedback back to the Coder.

This loop (Coder -> Reviewer -> Coder) continues until the Reviewer approves the work or the maximum iteration limit is reached.

## Configuration

Go to **Settings -> Agentic Workflows** to configure:

*   **Workspace Directory**: The local folder where the agents are allowed to read and write files. *Warning: Ensure this is a safe directory, as the agent can execute commands here.*
*   **Agent Roles**: Customize the system prompts for the Planner, Coder, and Reviewer to change their behavior or strictness.
*   **Max Iteration Loops**: Set a limit on how many times the Coder and Reviewer can loop to prevent infinite execution and control API costs.

## Usage

1. Click the **Terminal** icon next to the chat input to toggle Agentic Mode ON.
2. Type a complex request, e.g., "Create a new React component for a user profile card and save it to src/components/UserProfile.tsx".
3. Press Send. The UI will indicate that the agent is working.
4. Once the workflow completes, the final result will be displayed in the chat, and the files will be created in your workspace.
