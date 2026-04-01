package api

import (
	"encoding/json"
	"net/http"

	"github.com/Kynlos/EasyWebUI/internal/database"
	"github.com/Kynlos/EasyWebUI/internal/llm"
	"github.com/Kynlos/EasyWebUI/internal/models"
)

type ModelsResponse struct {
	Ollama    []string `json:"ollama"`
	OpenAI    []string `json:"openai"`
	Anthropic []string `json:"anthropic"`
	Google    []string `json:"google"`
	Groq      []string `json:"groq"`
}

func GetModelsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	settingsMap := make(map[string]string)

	// If POST, try to read settings from request body
	if r.Method == http.MethodPost {
		var reqSettings map[string]string
		if err := json.NewDecoder(r.Body).Decode(&reqSettings); err == nil {
			settingsMap = reqSettings
		}
	}

	// If GET or if POST didn't provide all settings, fallback to database
	if len(settingsMap) == 0 {
		var settings []models.Setting
		database.DB.Find(&settings)
		for _, s := range settings {
			settingsMap[s.Key] = s.Value
		}
	}

	ollamaURL := settingsMap["ollama_url"]
	if ollamaURL == "" {
		ollamaURL = "http://localhost:11434"
	}

	openAIKey := settingsMap["openai_api_key"]
	openAIURL := settingsMap["openai_url"]

	anthropicKey := settingsMap["anthropic_api_key"]
	anthropicURL := settingsMap["anthropic_url"]

	googleKey := settingsMap["google_api_key"]
	googleURL := settingsMap["google_url"]

	groqKey := settingsMap["groq_api_key"]
	groqURL := settingsMap["groq_url"]
	if groqURL == "" {
		groqURL = "https://api.groq.com/openai/v1"
	}

	response := ModelsResponse{
		Ollama:    []string{},
		OpenAI:    []string{},
		Anthropic: []string{},
		Google:    []string{},
		Groq:      []string{},
	}

	// Fetch Ollama models
	ollamaProvider := llm.NewOllamaProvider(ollamaURL)
	if models, err := ollamaProvider.ListModels(r.Context()); err == nil {
		response.Ollama = models
	}

	// Fetch OpenAI models if key is provided
	if openAIKey != "" {
		openAIProvider := llm.NewOpenAIProvider(openAIURL, openAIKey)
		if models, err := openAIProvider.ListModels(r.Context()); err == nil {
			response.OpenAI = models
		}
	}

	// Fetch Anthropic models if key is provided
	if anthropicKey != "" {
		anthropicProvider := llm.NewAnthropicProvider(anthropicURL, anthropicKey)
		if models, err := anthropicProvider.ListModels(r.Context()); err == nil {
			response.Anthropic = models
		}
	}

	// Fetch Google models if key is provided
	if googleKey != "" {
		googleProvider := llm.NewGoogleProvider(googleURL, googleKey)
		if models, err := googleProvider.ListModels(r.Context()); err == nil {
			response.Google = models
		}
	}

	// Fetch Groq models if key is provided (Groq is OpenAI compatible)
	if groqKey != "" {
		groqProvider := llm.NewOpenAIProvider(groqURL, groqKey)
		if models, err := groqProvider.ListModels(r.Context()); err == nil {
			response.Groq = models
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
