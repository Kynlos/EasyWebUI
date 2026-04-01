package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Kynlos/EasyWebUI/internal/database"
	"github.com/Kynlos/EasyWebUI/internal/models"
	"github.com/Kynlos/EasyWebUI/internal/rag"
	"github.com/google/uuid"
)

// GetDocumentsHandler returns a list of documents for the current user
func GetDocumentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := uint(1) // Hardcoded for now

	var documents []models.Document
	if err := database.DB.Where("user_id = ?", userID).Find(&documents).Error; err != nil {
		http.Error(w, "Failed to fetch documents", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(documents)
}

// UploadDocumentHandler handles file uploads for RAG
func UploadDocumentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse multipart form, 10 MB max memory
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Error retrieving file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	userID := uint(1) // Hardcoded for now
	docID := uuid.New().String()

	// Create uploads directory if it doesn't exist
	uploadDir := "./data/uploads"
	os.MkdirAll(uploadDir, os.ModePerm)

	// Save file to disk
	filePath := filepath.Join(uploadDir, docID+"_"+handler.Filename)
	dst, err := os.Create(filePath)
	if err != nil {
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}

	// Create database record
	doc := models.Document{
		ID:       docID,
		UserID:   userID,
		Filename: handler.Filename,
		MimeType: handler.Header.Get("Content-Type"),
		Size:     handler.Size,
		Status:   "pending",
	}

	if err := database.DB.Create(&doc).Error; err != nil {
		http.Error(w, "Failed to save document record", http.StatusInternalServerError)
		return
	}

	// Trigger background job for text extraction and embedding
	go func(docID, filePath string) {
		// 1. Extract Text
		text, err := rag.ExtractText(filePath)
		if err != nil {
			database.DB.Model(&models.Document{}).Where("id = ?", docID).Update("status", "error")
			return
		}

		// 2. Chunk Text
		chunks := rag.ChunkText(text, 500, 50) // 500 words per chunk, 50 word overlap

		// 3. Generate Embeddings (using default local Ollama for now)
		embedder := rag.NewOllamaEmbedder("http://localhost:11434", "nomic-embed-text")
		var embeddings [][]float32

		for _, chunk := range chunks {
			emb, err := embedder.Embed(context.Background(), chunk)
			if err != nil {
				database.DB.Model(&models.Document{}).Where("id = ?", docID).Update("status", "error")
				return
			}
			embeddings = append(embeddings, emb)
		}

		// 4. Store in Vector DB
		// In a real app, we'd initialize this once globally
		vStore, err := rag.NewSQLiteVectorStore("./data/easywebui.db")
		if err == nil {
			vStore.AddDocument(context.Background(), docID, chunks, embeddings)
		}

		// 5. Update document status
		database.DB.Model(&models.Document{}).Where("id = ?", docID).Updates(map[string]interface{}{
			"status":  "ready",
			"content": text,
		})

	}(docID, filePath)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(doc)
}
