# EasyWebUI Architecture & Implementation Plan

## 1. Overview
EasyWebUI is a completely cross-platform, zero-configuration clone of OpenWebUI. It is designed to be accessible to everyone, requiring no Docker or self-building. Users simply download a single executable and run it. It features a highly modular architecture with a powerful plugin system and marketplace.

## 2. Technology Stack Proposal
To achieve the "single executable, no Docker, cross-platform" requirement:
*   **Backend**: Go (Golang). Go compiles to a single, statically linked binary for Windows, macOS, and Linux. It has excellent performance, concurrency, and a rich ecosystem for web servers, database access, and API integrations.
*   **Frontend**: React (Next.js or Vite) + Tailwind CSS + shadcn/ui. The frontend will be built as static files and embedded directly into the Go binary using Go's `embed` package.
*   **Database**: SQLite (embedded by default for zero-setup) with an ORM (like GORM) to allow easy switching to PostgreSQL for enterprise deployments.
*   **Vector Database (RAG)**: SQLite with `sqlite-vec` extension or an embedded Go vector database for zero-setup local RAG, with adapters for external databases (Chroma, Pinecone, etc.).
*   **Plugin System**: WebAssembly (Wasm) or an embedded JS engine (like `goja`) for lightweight, secure plugins. For Python-based plugins (Pipelines), we can support an external runner or bundle a minimal Python runtime.

## 3. Core Architecture
*   **Single Binary**: The Go application serves both the REST/GraphQL API and the static frontend files.
*   **Modular Providers**: Interfaces for LLM providers (Ollama, OpenAI, Anthropic, etc.) allowing easy addition of new ones.
*   **Theming Engine**: CSS variables and a configuration system allowing users to create, export, and import themes.
*   **RBAC & Auth**: Built-in JWT authentication, local user management, and interfaces for OAuth/LDAP.

## 4. Plugin System Architecture
To achieve a highly modular and powerful plugin system while maintaining the "single executable, no Docker" requirement, we will implement a hybrid plugin architecture:

### A. In-Process Plugins (Lightweight & Fast)
*   **WebAssembly (Wasm)**: For high-performance, secure, and language-agnostic plugins. Developers can write plugins in Rust, Go, AssemblyScript, or C/C++ and compile them to Wasm. The Go backend will use a Wasm runtime (like `wazero`, which is pure Go and requires no CGO) to execute these plugins safely in a sandbox.
*   **Embedded JavaScript**: For simple scripting and quick extensions, we will embed a JavaScript engine (like `goja`, pure Go JS engine). This allows users to write simple JS snippets for message filtering, custom formatting, or basic API integrations directly in the UI.

### B. Out-of-Process Plugins (Native Python & Pipelines)
To fully support the requested "Native Python Function Calling Tool" and "Pipelines" without bloating the core Go binary or requiring complex local Python setups for basic users:
*   **RPC/gRPC Architecture**: The Go backend will expose a gRPC or JSON-RPC interface.
*   **Python Runner**: We will provide a lightweight, optional Python runner script/executable. When a user wants to use Python plugins (Pipelines), they run this runner alongside the main app. The runner connects to the Go backend via RPC.
*   **Bring Your Own Function (BYOF)**: Users can drop pure Python files into a specific directory. The Python runner detects them, registers their signatures with the Go backend via RPC, and executes them when the LLM calls the function.
*   **Pipelines Integration**: This RPC architecture perfectly mirrors the OpenWebUI Pipelines concept. The Go backend acts as the router, sending requests to the external Python Pipeline instance for processing (e.g., Langfuse monitoring, LibreTranslate, custom RAG logic) before or after the LLM call.

### C. Plugin Marketplace
*   **Registry**: A centralized (or decentralized/configurable) registry of plugins (Wasm modules, JS scripts, Python scripts).
*   **UI Integration**: The frontend will have a dedicated "Marketplace" tab where users can browse, install (download to local storage), and enable/disable plugins with a single click.
*   **Manifests**: Every plugin will have a `manifest.json` defining its name, version, permissions required (e.g., network access, file system access), and entry points (e.g., `on_message_send`, `on_tool_call`).

## 5. Feature Implementation Phases

### Phase 1: Foundation & Core Chat (Completed)
*   Project setup (Go backend, React frontend).
*   Embedded SQLite database setup.
*   Basic User Authentication (Local).
*   Ollama and OpenAI API integration.
*   Responsive Chat UI (Markdown, LaTeX support).
*   Theming system foundation.

### Phase 2: UI Structure & Settings (Completed)
*   Implement Sidebar for chat history and new chat button.
*   Implement Model Selection dropdown in the header.
*   Implement Settings Modal (General, Models, Plugins, Users).
*   Implement API endpoints for saving/loading settings.
*   Implement API endpoints for fetching available models (Ollama/OpenAI).

### Phase 2.5: Theme Persistence & Expanded Providers (Completed)
*   Implement theme persistence across sessions (localStorage).
*   Expand LLM Provider support (Google, Anthropic, OpenRouter, etc.).
*   Update Settings UI to allow configuring multiple OpenAI-compatible endpoints.

### Phase 3: Advanced Chat Features (History, Branching, Artifacts) (Completed)
*   Implement Chat History database models and API endpoints.
*   Update UI to fetch and display chat history in the sidebar.
*   Implement saving new messages to the database.
*   Implement conversation branching (editing past messages).
*   Implement Artifacts (Key-Value store) for persistent data.

### Phase 4: RAG & Tools (Document processing, Web Search, Function Calling) (Completed)
*   Implement Document/File upload API.
*   Implement basic text extraction (PDF, TXT, MD).
*   Implement simple vector store (using sqlite-vec or similar).
*   Implement Web Search tool integration (DuckDuckGo/SearXNG).
*   Implement Function Calling interface for LLMs.

### Phase 5: Plugin System & Marketplace (Completed)
*   Implement Wasm plugin runner.
*   Implement Python RPC plugin runner.
*   Create Plugin Marketplace UI.

### Phase 6: Agentic Coding Workflows (Completed)
*   **Workspace Integration**: Allow the LLM to read and write files within a designated workspace directory.
*   **Terminal Execution**: Provide the LLM with the ability to execute shell commands (with user approval or sandboxed).
*   **Multi-Agent Collaboration**: Enable workflows where multiple specialized agents (e.g., Planner, Coder, Reviewer) work together on a task.
*   **Iterative Refinement**: Implement a loop where the agent writes code, runs tests/linters, and fixes errors automatically.

### Phase 7: Enterprise Features (RBAC, SSO, Observability) (Completed)
*   Implement RBAC middleware.
*   Implement SSO/LDAP interfaces.
*   Add OpenTelemetry tracing.

## 6. Remaining Features to Implement (New Plan)

### Phase 8: Advanced UI & UX Polish
*   **Voice/Video Call Integration**: Implement WebRTC for hands-free communication.
*   **Image Generation UI**: Add UI components for DALL-E, local ComfyUI, and AUTOMATIC1111 integration.
*   **Model Builder UI**: Create a dedicated interface for building custom Ollama models and characters.
*   **PWA Configuration**: Add manifest and service workers for Progressive Web App support.
*   **Multilingual Support (i18n)**: Implement internationalization framework and initial translations.

### Phase 9: Advanced RAG & Data Management
*   **Cloud Storage Backends**: Implement interfaces for S3, Google Cloud Storage, and Azure Blob Storage.
*   **Advanced Vector DB Support**: Add adapters for ChromaDB, PGVector, Qdrant, Milvus, etc.
*   **Cloud-Native Integration**: Add native support for Google Drive and OneDrive/SharePoint file picking.

### Phase 10: Scalability & Deployment
*   **PostgreSQL Support**: Ensure full compatibility and migration paths for PostgreSQL.
*   **Redis Session Management**: Implement Redis-backed sessions for multi-worker deployments.
*   **WebSocket Support**: Upgrade chat communication to WebSockets for real-time streaming and scalability.

## 7. Next Steps
1.  Create a documentation website explaining all implemented features.
2.  Begin Phase 8 implementation.
