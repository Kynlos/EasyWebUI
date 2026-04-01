package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/Kynlos/EasyWebUI/internal/api"
	"github.com/Kynlos/EasyWebUI/internal/database"
	"github.com/Kynlos/EasyWebUI/internal/telemetry"
)

//go:embed all:ui/dist
var uiFS embed.FS

func main() {
	// Command-line flags
	host := flag.String("host", "127.0.0.1", "Host IP to bind to (e.g., 127.0.0.1 for local, 0.0.0.0 for public)")
	port := flag.String("port", "8080", "Port to listen on")
	dataDirFlag := flag.String("data-dir", "", "Directory to store database and files (defaults to ./data)")
	flag.Parse()

	// Initialize OpenTelemetry
	tp, err := telemetry.InitTracer()
	if err != nil {
		log.Fatalf("Failed to initialize tracer: %v", err)
	}
	defer telemetry.ShutdownTracer(context.Background(), tp)

	// Determine data directory
	dataDir := *dataDirFlag
	if dataDir == "" {
		dataDir = os.Getenv("EASYWEBUI_DATA_DIR")
		if dataDir == "" {
			// Default to a local data directory for development
			dataDir = "./data"
		}
	}

	// Ensure data directory exists
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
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

	// Serve embedded static files from the React build
	distFS, err := fs.Sub(uiFS, "ui/dist")
	if err != nil {
		log.Fatalf("Failed to load embedded UI files: %v", err)
	}

	// Custom file server handler to support React Router (SPA fallback to index.html)
	fileServer := http.FileServer(http.FS(distFS))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Check if the requested file exists in the embedded FS
		path := r.URL.Path
		if path == "/" {
			path = "index.html"
		} else {
			path = strings.TrimPrefix(path, "/")
		}

		_, err := distFS.Open(path)
		if os.IsNotExist(err) {
			// File not found, serve index.html for SPA routing
			indexFile, err := distFS.Open("index.html")
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}
			defer indexFile.Close()

			stat, _ := indexFile.Stat()
			http.ServeContent(w, r, "index.html", stat.ModTime(), indexFile.(io.ReadSeeker))
			return
		} else if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// File exists, serve it normally
		fileServer.ServeHTTP(w, r)
	})

	addr := fmt.Sprintf("%s:%s", *host, *port)

	fmt.Println("\n==================================================")
	fmt.Println("🚀 EasyWebUI is running!")
	fmt.Println("==================================================")
	fmt.Printf("🌐 Local URL: http://localhost:%s\n", *port)
	if *host != "127.0.0.1" && *host != "localhost" {
		fmt.Printf("🌐 Network URL: http://%s:%s\n", *host, *port)
	}
	fmt.Println("==================================================\n")

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
