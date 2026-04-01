package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Kynlos/EasyWebUI/internal/database"
	"github.com/Kynlos/EasyWebUI/internal/models"
	"github.com/google/uuid"
)

// GetArtifactsHandler returns a list of artifacts for the current user
func GetArtifactsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := uint(1) // Hardcoded for now

	var artifacts []models.Artifact
	if err := database.DB.Where("user_id = ? OR scope = ?", userID, "shared").Find(&artifacts).Error; err != nil {
		http.Error(w, "Failed to fetch artifacts", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(artifacts)
}

// CreateArtifactHandler creates or updates an artifact
func CreateArtifactHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := uint(1) // Hardcoded for now

	var req struct {
		Key   string `json:"key"`
		Value string `json:"value"`
		Scope string `json:"scope"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Scope == "" {
		req.Scope = "personal"
	}

	var artifact models.Artifact
	result := database.DB.Where("user_id = ? AND key = ?", userID, req.Key).First(&artifact)

	if result.Error != nil {
		// Create new
		artifact = models.Artifact{
			ID:     uuid.New().String(),
			UserID: userID,
			Key:    req.Key,
			Value:  req.Value,
			Scope:  req.Scope,
		}
		database.DB.Create(&artifact)
	} else {
		// Update existing
		artifact.Value = req.Value
		artifact.Scope = req.Scope
		database.DB.Save(&artifact)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(artifact)
}

// GetArtifactHandler returns a specific artifact by key
func GetArtifactHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := uint(1) // Hardcoded for now

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}
	key := parts[3]

	var artifact models.Artifact
	if err := database.DB.Where("(user_id = ? OR scope = ?) AND key = ?", userID, "shared", key).First(&artifact).Error; err != nil {
		http.Error(w, "Artifact not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(artifact)
}
