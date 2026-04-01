package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"context"

	"github.com/Kynlos/EasyWebUI/internal/api"
	"github.com/Kynlos/EasyWebUI/internal/database"
	"github.com/Kynlos/EasyWebUI/internal/telemetry"
)

func main() {
	fmt.Println("Starting EasyWebUI...")

	// Initialize OpenTelemetry
	tp, err := telemetry.InitTracer()
	if err != nil {
		log.Fatalf("Failed to initialize tracer: %v", err)
	}
	defer telemetry.ShutdownTracer(context.Background(), tp)

	// Determine data directory
	dataDir := os.Getenv("EASYWEBUI_DATA_DIR")
	if dataDir == "" {
		// Default to a local data directory for development
		dataDir = "./data"
	}

	// Initialize Database
	dbPath := filepath.Join(dataDir, "easywebui.db")
	database.InitDB(dbPath)

	// Initialize Redis (optional, for scalable session management)
	database.InitRedis()

	// API Endpoints
	http.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	})

	// Auth Endpoints
	http.HandleFunc("/api/auth/login", api.LoginHandler)
	http.HandleFunc("/api/auth/register", api.RegisterHandler)

	// Settings Endpoints
	http.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			api.GetSettingsHandler(w, r)
		} else if r.Method == http.MethodPost {
			api.UpdateSettingsHandler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Models Endpoints
	http.HandleFunc("/api/models", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodPost {
			api.GetModelsHandler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Chat Endpoints
	http.HandleFunc("/api/chats", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			api.GetChatsHandler(w, r)
		} else if r.Method == http.MethodPost {
			api.CreateChatHandler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Dynamic route handling for /api/chats/{id}/messages
	http.HandleFunc("/api/chats/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/messages") {
			if r.Method == http.MethodGet {
				api.GetChatMessagesHandler(w, r)
			} else if r.Method == http.MethodPost {
				api.AddMessageHandler(w, r)
			} else {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
		} else {
			http.NotFound(w, r)
		}
	})

	// Artifacts Endpoints
	http.HandleFunc("/api/artifacts", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			api.GetArtifactsHandler(w, r)
		} else if r.Method == http.MethodPost {
			api.CreateArtifactHandler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/api/artifacts/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			api.GetArtifactHandler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Documents Endpoints
	http.HandleFunc("/api/documents", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			api.GetDocumentsHandler(w, r)
		} else if r.Method == http.MethodPost {
			api.UploadDocumentHandler(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Agentic Workflow Endpoint
	http.HandleFunc("/api/agent/task", api.AgenticTaskHandler)

	// WebSocket Endpoint for real-time chat streaming
	http.HandleFunc("/ws", api.WebSocketHandler)

	// Serve static files from the React build
	fs := http.FileServer(http.Dir("./ui/dist"))
	http.Handle("/", fs)

	port := ":8080"
	fmt.Printf("Server listening on port %s\n", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
