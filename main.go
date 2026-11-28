
package main
import (
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
    "strings"
    "sync/atomic"

    "github.com/joho/godotenv"
    "github.com/zanis-vuskans/chirpy/internal/database"
    _ "github.com/lib/pq"
)



type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
}

// Middleware that increments the counter for every request
func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

type chirpRequest struct {
    Body string `json:"body"`
}

type chirpResponse struct {
    Error string `json:"error,omitempty"`
    CleanedBody string `json:"cleaned_body,omitempty"`
}

func main() {
	// Load environment variables from .env
    err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file")
    }

    // Get database connection string
    dbURL := os.Getenv("DB_URL")

	//Open database connection
	db, err := sql.Open("postgres", dbURL)

	// Check if the connection is successful
	if err != nil {
		log.Fatal("Error connecting to the database: ", err)
	}

	dbQueries := database.New(db)

	const port = "8080"
	

	apiCfg := apiConfig{
		db: dbQueries,
	}

	// Create a new ServeMux
	mux := http.NewServeMux()

	// Create the file server
	fileServer := http.FileServer(http.Dir("."))

	// Register the file server with middleware on /app/
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(
		http.StripPrefix("/app", fileServer),
	))

	// Metrics endpoint
	mux.HandleFunc("GET /admin/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		fmt.Fprintf(w, `
			<html>
				<body>
					<h1>Welcome, Chirpy Admin</h1>
					<p>Chirpy has been visited %d times!</p>
				</body>
			</html>`, apiCfg.fileserverHits.Load())
	})

	// Chirp validation endpoint
	mux.HandleFunc("POST /api/validate_chirp", func(w http.ResponseWriter, r *http.Request) {
		// Decode JSON request body
		decoder := json.NewDecoder(r.Body)

		var req chirpRequest
		err := decoder.Decode(&req)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(chirpResponse{
				Error: "Invalid JSON",
			})
			return
		}

		// Validate chirp length (maximum 140 characters)
		if len(req.Body) > 140 {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(chirpResponse{
				Error: "Chirp is too long",
			})
			return
		}

		// Chirp is valid
		words := strings.Fields(req.Body)
		for i, word := range words {
			word = strings.ToLower(word)
			if word == "kerfuffle" || word == "sharbert" || word == "fornax" {
				words[i] = "****"
			}
		}
		
		req.Body = strings.Join(words, " ")

		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(chirpResponse{
			CleanedBody: req.Body,
		})
	})

	// Health endpoint
	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("POST /admin/reset", func(w http.ResponseWriter, r *http.Request) {
		apiCfg.fileserverHits.Store(0)

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hits reset to 0"))
	})

	// Create the HTTP server
	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	fmt.Println("Server starting on port", port)

	err = server.ListenAndServe()
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
