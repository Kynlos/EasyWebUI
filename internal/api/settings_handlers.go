package api

import (
	"encoding/json"
	"net/http"

	"github.com/Kynlos/EasyWebUI/internal/database"
	"github.com/Kynlos/EasyWebUI/internal/models"
)

type SettingsRequest []struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func GetSettingsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var settings []models.Setting
	if err := database.DB.Find(&settings).Error; err != nil {
		http.Error(w, "Failed to fetch settings", http.StatusInternalServerError)
		return
	}

	settingsMap := make(map[string]string)
	for _, s := range settings {
		settingsMap[s.Key] = s.Value
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(settingsMap)
}

func UpdateSettingsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// TODO: Add authentication and authorization check here (admin only)

	var req SettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	for _, item := range req {
		var setting models.Setting
		// Try to find existing setting
		result := database.DB.Where("key = ?", item.Key).First(&setting)

		if result.Error != nil {
			// Create new setting
			setting = models.Setting{Key: item.Key, Value: item.Value}
			database.DB.Create(&setting)
		} else {
			// Update existing setting
			setting.Value = item.Value
			database.DB.Save(&setting)
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Settings updated successfully"})
}
