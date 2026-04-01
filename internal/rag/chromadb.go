package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// ChromaDBStore implements VectorStore using an external ChromaDB instance
type ChromaDBStore struct {
	BaseURL    string
	Collection string
	Client     *http.Client
}

func NewChromaDBStore(baseURL, collection string) *ChromaDBStore {
	if baseURL == "" {
		baseURL = "http://localhost:8000"
	}
	if collection == "" {
		collection = "easywebui_docs"
	}
	return &ChromaDBStore{
		BaseURL:    baseURL,
		Collection: collection,
		Client:     &http.Client{},
	}
}

func (s *ChromaDBStore) AddDocument(ctx context.Context, docID string, chunks []string, embeddings [][]float32) error {
	// 1. Ensure collection exists (or create it)
	// This is a simplified implementation. In a real app, you'd check if it exists first.

	// 2. Add embeddings to collection
	url := fmt.Sprintf("%s/api/v1/collections/%s/add", s.BaseURL, s.Collection)

	var ids []string
	var metadatas []map[string]string

	for i, chunk := range chunks {
		ids = append(ids, fmt.Sprintf("%s_%d", docID, i))
		metadatas = append(metadatas, map[string]string{
			"doc_id": docID,
			"chunk":  chunk,
		})
	}

	reqBody := map[string]interface{}{
		"ids":        ids,
		"embeddings": embeddings,
		"metadatas":  metadatas,
		"documents":  chunks,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.Client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to connect to ChromaDB: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("chromadb error: %s", string(bodyBytes))
	}

	return nil
}

func (s *ChromaDBStore) Search(ctx context.Context, queryEmbedding []float32, limit int) ([]SearchResult, error) {
	url := fmt.Sprintf("%s/api/v1/collections/%s/query", s.BaseURL, s.Collection)

	reqBody := map[string]interface{}{
		"query_embeddings": [][]float32{queryEmbedding},
		"n_results":        limit,
		"include":          []string{"metadatas", "documents", "distances"},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.Client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ChromaDB: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("chromadb error: %s", string(bodyBytes))
	}

	var result struct {
		Ids       [][]string            `json:"ids"`
		Distances [][]float32           `json:"distances"`
		Metadatas [][]map[string]string `json:"metadatas"`
		Documents [][]string            `json:"documents"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	var searchResults []SearchResult
	if len(result.Ids) > 0 {
		for i := range result.Ids[0] {
			docID := result.Metadatas[0][i]["doc_id"]
			searchResults = append(searchResults, SearchResult{
				DocID:    docID,
				Chunk:    result.Documents[0][i],
				Distance: result.Distances[0][i],
			})
		}
	}

	return searchResults, nil
}
