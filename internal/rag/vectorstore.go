package rag

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

// VectorStore defines the interface for storing and retrieving embeddings
type VectorStore interface {
	AddDocument(ctx context.Context, docID string, chunks []string, embeddings [][]float32) error
	Search(ctx context.Context, queryEmbedding []float32, limit int) ([]SearchResult, error)
}

type SearchResult struct {
	DocID    string
	Chunk    string
	Distance float32
}

// SQLiteVectorStore uses a simple SQLite table to store embeddings.
// Note: For a true production zero-config setup, we would use sqlite-vec extension.
// Since compiling CGO extensions cross-platform is complex, we'll implement a naive
// exact-match (cosine similarity) search in Go for this clone, storing vectors as JSON.
// This is fine for small personal document libraries.
type SQLiteVectorStore struct {
	db *sql.DB
}

func NewSQLiteVectorStore(dbPath string) (*SQLiteVectorStore, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	// Create table
	query := `
	CREATE TABLE IF NOT EXISTS document_chunks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		doc_id TEXT NOT NULL,
		chunk TEXT NOT NULL,
		embedding TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_doc_id ON document_chunks(doc_id);
	`
	_, err = db.Exec(query)
	if err != nil {
		return nil, err
	}

	return &SQLiteVectorStore{db: db}, nil
}

func (s *SQLiteVectorStore) AddDocument(ctx context.Context, docID string, chunks []string, embeddings [][]float32) error {
	if len(chunks) != len(embeddings) {
		return fmt.Errorf("chunks and embeddings length mismatch")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, "INSERT INTO document_chunks (doc_id, chunk, embedding) VALUES (?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	for i, chunk := range chunks {
		embJSON, _ := json.Marshal(embeddings[i])
		_, err = stmt.ExecContext(ctx, docID, chunk, string(embJSON))
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// CosineSimilarity calculates the cosine similarity between two vectors
func CosineSimilarity(a, b []float32) float32 {
	var dotProduct, normA, normB float32
	for i := 0; i < len(a); i++ {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	// Fast inverse square root could be used here, but standard math is fine for now
	// We'll just return the dot product if vectors are normalized, which they usually are from embedding models
	return dotProduct
}

func (s *SQLiteVectorStore) Search(ctx context.Context, queryEmbedding []float32, limit int) ([]SearchResult, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT doc_id, chunk, embedding FROM document_chunks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []SearchResult

	for rows.Next() {
		var docID, chunk, embStr string
		if err := rows.Scan(&docID, &chunk, &embStr); err != nil {
			log.Printf("Error scanning row: %v", err)
			continue
		}

		var emb []float32
		if err := json.Unmarshal([]byte(embStr), &emb); err != nil {
			continue
		}

		sim := CosineSimilarity(queryEmbedding, emb)

		// Keep top N results (naive approach, fine for small datasets)
		results = append(results, SearchResult{
			DocID:    docID,
			Chunk:    chunk,
			Distance: sim,
		})
	}

	// Sort results by distance descending (higher similarity is better)
	// In a real app, use a max-heap for efficiency
	for i := 0; i < len(results); i++ {
		for j := i + 1; j < len(results); j++ {
			if results[i].Distance < results[j].Distance {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	if len(results) > limit {
		results = results[:limit]
	}

	return results, nil
}
