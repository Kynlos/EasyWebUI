# EasyWebUI

EasyWebUI is a powerful, extensible, and easy-to-use web interface for interacting with various Large Language Models (LLMs), managing documents with Retrieval-Augmented Generation (RAG), and executing agentic workflows.

## Features

*   **Multi-Provider LLM Support:** Connect to OpenAI, Anthropic, Google Gemini, and local models via Ollama.
*   **Retrieval-Augmented Generation (RAG):** Upload documents, embed them using ChromaDB, and chat with your data.
*   **Agentic Workflows:** Utilize tools like web search, Python execution, and custom WASM plugins to give your LLMs agency.
*   **Artifacts:** Generate and manage code, documents, and other structured outputs directly within the chat interface.
*   **Role-Based Access Control (RBAC):** Secure your instance with granular permissions and SSO integration.
*   **Extensible Plugin System:** Add new capabilities using Python RPC or WebAssembly (WASM) plugins.

## Prerequisites

Before you begin, ensure you have the following installed:

*   [Go](https://golang.org/doc/install) (1.21 or later)
*   [Node.js](https://nodejs.org/en/download/) (v18 or later) and npm
*   [Git](https://git-scm.com/downloads)

## Getting Started

### 1. Clone the Repository

```bash
git clone https://github.com/Kynlos/EasyWebUI.git
cd EasyWebUI
```

### 2. Install Dependencies

Install the root dependencies (used for managing the project):

```bash
npm install
```

Install the UI dependencies:

```bash
cd ui
npm install
cd ..
```

Install the Documentation dependencies:

```bash
cd docs
npm install
cd ..
```

### 3. Running the Application

We have provided convenient scripts to launch and manage the entire stack (UI, Docs, and Go Backend) simultaneously.

**To start the application:**

```bash
npm start
```
*(This runs `npm run dev` under the hood, which uses `concurrently` to start all services).*

*   **UI:** `http://localhost:5173`
*   **Backend API:** `http://localhost:8080`
*   **Documentation:** `http://localhost:5174`

**To stop the application:**

```bash
npm run stop
```
*(This will forcefully terminate the Node.js and Go processes associated with the application).*

## Architecture

EasyWebUI is built with a modern stack:

*   **Frontend:** React, TypeScript, Vite, Tailwind CSS
*   **Backend:** Go, SQLite (default) / PostgreSQL, Redis (optional for caching/sessions)
*   **Vector Database:** ChromaDB (for RAG)
*   **Documentation:** VitePress

## Documentation

For detailed information on configuration, adding new models, creating plugins, and more, please refer to the documentation site (running locally at `http://localhost:5174` when you start the app).

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

[MIT License](LICENSE)
