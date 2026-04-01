# Architecture

EasyWebUI is built with a focus on simplicity, performance, and cross-platform compatibility.

## Core Technologies

*   **Backend**: Go (Golang). Chosen for its ability to compile to a single, statically linked binary without external dependencies.
*   **Frontend**: React + Vite + Tailwind CSS. The frontend is built as static files and embedded directly into the Go binary using Go's `embed` package.
*   **Database**: SQLite. Embedded directly into the application using a pure Go driver (`github.com/glebarez/sqlite`) to avoid CGO requirements, ensuring easy cross-compilation.

## Key Components

### 1. Single Binary Deployment
The entire application, including the web server, API, database engine, and frontend assets, is packaged into a single executable file.

### 2. Modular LLM Providers
The backend uses a common `Provider` interface, allowing seamless integration with various LLM backends:
*   Local: Ollama
*   Cloud: OpenAI, Anthropic, Google Gemini, OpenRouter

### 3. Hybrid Plugin System
To maintain the single-binary requirement while offering extensibility:
*   **In-Process**: WebAssembly (Wasm) plugins executed via `wazero` for secure, lightweight extensions.
*   **Out-of-Process**: Python RPC (Pipelines) for complex workflows requiring the Python ecosystem.

### 4. Local RAG
Retrieval-Augmented Generation is handled locally using an embedded SQLite vector store and local embedding models (via Ollama), ensuring privacy and zero setup.
