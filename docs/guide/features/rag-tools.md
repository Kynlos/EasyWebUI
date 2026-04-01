# RAG & Tools

EasyWebUI includes built-in support for Retrieval-Augmented Generation (RAG) and Tool Calling (Function Calling).

## Local RAG (Retrieval-Augmented Generation)

RAG allows you to "chat with your documents." EasyWebUI handles this entirely locally for maximum privacy.

### How it works:
1.  **Upload**: Upload documents (PDF, TXT, MD, CSV, Code) via the UI.
2.  **Extraction**: The backend extracts the text from the files.
3.  **Embedding**: The text is chunked and converted into vector embeddings using a local model (default: `nomic-embed-text` via Ollama).
4.  **Storage**: Embeddings are stored in the local SQLite database.
5.  **Retrieval**: When you ask a question, the system finds the most relevant document chunks and injects them into the LLM's context.

### Configuration
Go to **Settings -> Documents & RAG** to configure:
*   **Embedding Model**: Choose the provider and model used for generating vectors.
*   **Chunking Strategy**: Adjust chunk size and overlap for optimal retrieval.
*   **Retrieval Parameters**: Set how many results (Top K) to inject into the prompt.

## Tools (Function Calling)

Tools allow the LLM to interact with the outside world.

### Built-in Tools
*   **Web Search**: Allows the LLM to search the internet for up-to-date information. It currently supports a basic DuckDuckGo scraper or integration with a self-hosted SearXNG instance.

### Custom Tools
You can add custom tools via the Plugin System (see Plugins documentation).
