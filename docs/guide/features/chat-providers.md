# Core Chat & Providers

EasyWebUI provides a rich chat interface and supports multiple LLM providers.

## Chat Interface

The chat interface is designed to be clean, responsive, and feature-rich:

*   **Markdown Support**: Full support for rendering Markdown, including tables, code blocks with syntax highlighting, and lists.
*   **LaTeX Math**: Render complex mathematical equations using LaTeX syntax (e.g., `$E = mc^2$`).
*   **Chat History**: Conversations are automatically saved to the local database and accessible from the sidebar.
*   **Branching**: Edit past messages to create new conversation branches (coming soon).

## Supported Providers

You can configure multiple providers simultaneously in the **Settings -> Model Providers** menu.

### Local Models (Ollama)
Connect to a local Ollama instance.
*   **Base URL**: Usually `http://localhost:11434`

### OpenAI & Compatible APIs
Connect to OpenAI or any API that uses the OpenAI format (e.g., LMStudio, vLLM).
*   **Base URL**: `https://api.openai.com/v1` (or your custom endpoint)
*   **API Key**: Your secret key.

### Groq
Connect to Groq's ultra-fast inference API (uses OpenAI compatible format).
*   **Base URL**: `https://api.groq.com/openai/v1`
*   **API Key**: Your Groq API key.

### Anthropic
Connect to Anthropic's Claude models.
*   **Base URL**: `https://api.anthropic.com/v1`
*   **API Key**: Your secret key.

### Google Gemini
Connect to Google's Gemini models.
*   **API Key**: Your Google AI Studio API key.

### OpenRouter
A convenient preset for OpenRouter, which aggregates many models.
*   **Base URL**: `https://openrouter.ai/api/v1`
*   **API Key**: Your OpenRouter key.
