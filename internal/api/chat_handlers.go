package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/Kynlos/EasyWebUI/internal/auth"
	"github.com/Kynlos/EasyWebUI/internal/database"
	"github.com/Kynlos/EasyWebUI/internal/llm"
	"github.com/Kynlos/EasyWebUI/internal/models"
	"github.com/google/uuid"
)

// Middleware to extract user from token
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := auth.ValidateToken(tokenString)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Add user ID to context or request (for simplicity here, we'll just pass it via a custom header or context in a real app)
		// For this clone, we'll just set it as a header to pass to the handler
		r.Header.Set("X-User-ID", string(rune(claims.UserID))) // Hacky, better to use context
		next.ServeHTTP(w, r)
	}
}

// GetChatsHandler returns a list of chats for the current user
func GetChatsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// TODO: Get actual user ID from auth middleware
	userID := uint(1) // Hardcoded for now until frontend auth is fully wired

	var chats []models.Chat
	if err := database.DB.Where("user_id = ?", userID).Order("updated_at desc").Find(&chats).Error; err != nil {
		http.Error(w, "Failed to fetch chats", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(chats)
}

// CreateChatHandler creates a new chat session
func CreateChatHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := uint(1) // Hardcoded for now

	var req struct {
		Title string `json:"title"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	if req.Title == "" {
		req.Title = "New Chat"
	}

	chat := models.Chat{
		ID:     uuid.New().String(),
		UserID: userID,
		Title:  req.Title,
	}

	if err := database.DB.Create(&chat).Error; err != nil {
		http.Error(w, "Failed to create chat", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(chat)
}

// GetChatMessagesHandler returns messages for a specific chat
func GetChatMessagesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract chat ID from URL path (e.g., /api/chats/{id}/messages)
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}
	chatID := parts[3]

	var messages []models.ChatMessage
	if err := database.DB.Where("chat_id = ?", chatID).Order("created_at asc").Find(&messages).Error; err != nil {
		http.Error(w, "Failed to fetch messages", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}

// AddMessageHandler adds a message to a chat and triggers an LLM response
func AddMessageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}
	chatID := parts[3]

	var req struct {
		Role     string  `json:"role"`
		Content  string  `json:"content"`
		Model    string  `json:"model"`
		Provider string  `json:"provider"`
		ParentID *string `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("[AddMessage] model=%q provider=%q role=%q chatID=%s", req.Model, req.Provider, req.Role, chatID)

	// 1. Save the user's message (only if it's a user message, the UI might send assistant messages for edits)
	var userMsg models.ChatMessage
	if req.Role == "user" {
		userMsg = models.ChatMessage{
			ID:       uuid.New().String(),
			ChatID:   chatID,
			Role:     req.Role,
			Content:  req.Content,
			Model:    req.Model,
			ParentID: req.ParentID,
		}

		if err := database.DB.Create(&userMsg).Error; err != nil {
			http.Error(w, "Failed to save user message", http.StatusInternalServerError)
			return
		}

		// Update chat's updated_at timestamp
		database.DB.Model(&models.Chat{}).Where("id = ?", chatID).Update("updated_at", userMsg.CreatedAt)
	}

	// 2. Fetch chat history to send to LLM
	var history []models.ChatMessage
	if err := database.DB.Where("chat_id = ?", chatID).Order("created_at asc").Find(&history).Error; err != nil {
		http.Error(w, "Failed to fetch chat history", http.StatusInternalServerError)
		return
	}

	var llmMessages []llm.Message
	for _, m := range history {
		llmMessages = append(llmMessages, llm.Message{
			Role:    m.Role,
			Content: m.Content,
		})
	}

	// 3. Determine which provider to use
	var settings []models.Setting
	database.DB.Find(&settings)
	settingsMap := make(map[string]string)
	for _, s := range settings {
		settingsMap[s.Key] = s.Value
	}

	var provider llm.Provider

	// Use the explicit provider field from the frontend if available
	switch strings.ToLower(req.Provider) {
	case "groq":
		groqURL := settingsMap["groq_url"]
		if groqURL == "" {
			groqURL = "https://api.groq.com/openai/v1"
		}
		if settingsMap["groq_api_key"] == "" {
			http.Error(w, "Groq API key not configured. Please set it in Settings > Model Providers.", http.StatusBadRequest)
			return
		}
		provider = llm.NewOpenAIProvider(groqURL, settingsMap["groq_api_key"])
	case "openai":
		if settingsMap["openai_api_key"] == "" {
			http.Error(w, "OpenAI API key not configured. Please set it in Settings > Model Providers.", http.StatusBadRequest)
			return
		}
		openAIURL := settingsMap["openai_url"]
		if openAIURL == "" {
			openAIURL = "https://api.openai.com/v1"
		}
		provider = llm.NewOpenAIProvider(openAIURL, settingsMap["openai_api_key"])
	case "anthropic":
		if settingsMap["anthropic_api_key"] == "" {
			http.Error(w, "Anthropic API key not configured. Please set it in Settings > Model Providers.", http.StatusBadRequest)
			return
		}
		anthropicURL := settingsMap["anthropic_url"]
		if anthropicURL == "" {
			anthropicURL = "https://api.anthropic.com/v1"
		}
		provider = llm.NewAnthropicProvider(anthropicURL, settingsMap["anthropic_api_key"])
	case "google":
		if settingsMap["google_api_key"] == "" {
			http.Error(w, "Google API key not configured. Please set it in Settings > Model Providers.", http.StatusBadRequest)
			return
		}
		provider = llm.NewGoogleProvider(settingsMap["google_url"], settingsMap["google_api_key"])
	case "ollama":
		ollamaURL := settingsMap["ollama_url"]
		if ollamaURL == "" {
			ollamaURL = "http://localhost:11434"
		}
		provider = llm.NewOllamaProvider(ollamaURL)
	default:
		// Legacy fallback: guess from model name (for old clients that don't send provider)
		log.Printf("[AddMessage] No explicit provider, falling back to model-name heuristic for model=%q", req.Model)
		modelLower := strings.ToLower(req.Model)

		// Check if it's an Ollama model first (they usually don't have standard prefixes like gpt- or claude-)
		// But we should only fallback to Ollama if we don't have a strong match for another provider

		if settingsMap["openai_api_key"] != "" && (strings.Contains(modelLower, "gpt") || strings.Contains(modelLower, "o1") || strings.Contains(modelLower, "o3")) {
			openAIURL := settingsMap["openai_url"]
			if openAIURL == "" {
				openAIURL = "https://api.openai.com/v1"
			}
			provider = llm.NewOpenAIProvider(openAIURL, settingsMap["openai_api_key"])
		} else if settingsMap["anthropic_api_key"] != "" && strings.Contains(modelLower, "claude") {
			anthropicURL := settingsMap["anthropic_url"]
			if anthropicURL == "" {
				anthropicURL = "https://api.anthropic.com/v1"
			}
			provider = llm.NewAnthropicProvider(anthropicURL, settingsMap["anthropic_api_key"])
		} else if settingsMap["google_api_key"] != "" && strings.Contains(modelLower, "gemini") {
			provider = llm.NewGoogleProvider(settingsMap["google_url"], settingsMap["google_api_key"])
		} else if settingsMap["groq_api_key"] != "" && (strings.Contains(modelLower, "llama") || strings.Contains(modelLower, "mixtral") || strings.Contains(modelLower, "gemma") || strings.Contains(modelLower, "whisper") || strings.Contains(modelLower, "deepseek")) {
			groqURL := settingsMap["groq_url"]
			if groqURL == "" {
				groqURL = "https://api.groq.com/openai/v1"
			}
			provider = llm.NewOpenAIProvider(groqURL, settingsMap["groq_api_key"])
		} else {
			ollamaURL := settingsMap["ollama_url"]
			if ollamaURL == "" {
				ollamaURL = "http://localhost:11434"
			}
			provider = llm.NewOllamaProvider(ollamaURL)
		}
	}

	log.Printf("[AddMessage] Using provider: %T for model: %s", provider, req.Model)

	// 4. Send request to LLM
	llmReq := llm.ChatRequest{
		Model:    req.Model,
		Messages: llmMessages,
		Stream:   false, // For now, we'll do non-streaming. Streaming requires WebSocket or SSE.
	}

	llmResp, err := provider.Chat(r.Context(), llmReq)
	if err != nil {
		http.Error(w, "Failed to get response from LLM: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 5. Save the assistant's response
	var parentID *string
	if req.Role == "user" {
		parentID = &userMsg.ID
	} else {
		parentID = req.ParentID
	}

	assistantMsg := models.ChatMessage{
		ID:       uuid.New().String(),
		ChatID:   chatID,
		Role:     "assistant",
		Content:  llmResp.Message.Content,
		Model:    req.Model,
		ParentID: parentID,
	}

	if err := database.DB.Create(&assistantMsg).Error; err != nil {
		http.Error(w, "Failed to save assistant message", http.StatusInternalServerError)
		return
	}

	database.DB.Model(&models.Chat{}).Where("id = ?", chatID).Update("updated_at", assistantMsg.CreatedAt)

	// 6. Return the assistant's response to the client
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(assistantMsg)
}
