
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
	"github.com/google/uuid"
	"time"
	"context"
	"errors"

	
    "github.com/joho/godotenv"
    "github.com/zanis-vuskans/chirpy/internal/database"
	"github.com/zanis-vuskans/chirpy/internal/auth"
    _ "github.com/lib/pq"
)



type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
	secretKey      string
	polkaKey      string
}

type chirpRequest struct {
    Body string `json:"body"`
	//UserID uuid.UUID `json:"user_id"`
}

type createUserRequest struct {
    Email string `json:"email"`
	Password string `json:"password"`
}

type loginUserRequest struct {
	Email string `json:"email"`
	Password string `json:"password"`
	ExpiresIn *int `json:"expires_in_seconds"`
}

type userResponse struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Token	 string    `json:"token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	IsChirpyRed bool `json:"is_chirpy_red,omitempty"`
}

type chirpResponse struct {
    Error string `json:"error,omitempty"`
    CleanedBody string `json:"cleaned_body,omitempty"`
}

type webhookRequest struct {
	Event string `json:"event"`
	Data  struct {
		UserID string `json:"user_id"`
	} `json:"data"`
}

// database models
type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	HashedPassword string `json:"hashed_password"`
	IsChirpyRed bool `json:"is_chirpy_red"`
}
type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
 	UserID   uuid.UUID `json:"user_id"`
}
type RefreshToken struct {
	Token     string    `json:"token"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UserID    uuid.UUID `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
}

// Middleware that increments the counter for every request
func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

// helper function to extract the Bearer token from the Authorization header
func bearerToken(r *http.Request) (string, error) {
	h := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if len(h) < len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
		return "", errors.New("missing or malformed authorization header")
	}
	tok := strings.TrimSpace(h[len(prefix):])
	if tok == "" {
		return "", errors.New("missing token")
	}
	return tok, nil
}

// add user to database
func (cfg *apiConfig) createUser(email, hashedPassword string) (User, error) {
	user, err := cfg.db.CreateUser(context.Background(), database.CreateUserParams{
		Email:          email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		return User{}, err
	}

	return User{
		ID:             user.ID,
		CreatedAt:      user.CreatedAt,
		UpdatedAt:      user.UpdatedAt,
		Email:          user.Email,
		HashedPassword: user.HashedPassword,
		IsChirpyRed:    user.IsChirpyRed,
	}, nil
}
// get user by email from database
func (cfg *apiConfig) getUserByEmail(email string) (User, error) {
	user, err := cfg.db.GetUserByEmail(context.Background(), email)
	if err != nil {
		return User{}, err
	}
	return User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
		HashedPassword: user.HashedPassword,
		IsChirpyRed:    user.IsChirpyRed,
	}, nil
}

// update user email and password in database
func (cfg *apiConfig) updateUserEmailAndPassword(userID uuid.UUID, newEmail, newHashedPassword string) (User, error) {
	updatedUser, err := cfg.db.UpdateUserEmailAndPassword(context.Background(), database.UpdateUserEmailAndPasswordParams{
		Email:          newEmail,
		HashedPassword: newHashedPassword,
		ID:             userID,
	})
	if err != nil {
		return User{}, err
	}
	return User{
		ID:        updatedUser.ID,
		CreatedAt: updatedUser.CreatedAt,
		UpdatedAt: updatedUser.UpdatedAt,
		Email:     updatedUser.Email,
		HashedPassword: updatedUser.HashedPassword,
		IsChirpyRed:    updatedUser.IsChirpyRed,
	}, nil
}
// upgrade user to chirpy red in database
func (cfg *apiConfig) upgradeUserToRed(ctx context.Context, userID uuid.UUID) (User, error) {
	updatedUser, err := cfg.db.UpgradeUserToRed(ctx, userID)
	if err != nil {
		return User{}, err
	}
	return User{
		ID:             updatedUser.ID,
		CreatedAt:      updatedUser.CreatedAt,
		UpdatedAt:      updatedUser.UpdatedAt,
		Email:          updatedUser.Email,
		HashedPassword: updatedUser.HashedPassword,
		IsChirpyRed:    updatedUser.IsChirpyRed,
	}, nil
}

// add chirp to database
func (cfg *apiConfig) createChirp(body string, userID uuid.UUID) (Chirp, error) {
	chirp, err := cfg.db.CreateChirp(context.Background(), database.CreateChirpParams{
		Body:   body,
		UserID: userID,
	})
	
	if err != nil {
		return Chirp{}, err
	}

	return Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:   chirp.UserID,
	}, nil
}
// get chirp by ID from database
func (cfg *apiConfig) getChirpByID(chirpID uuid.UUID) (Chirp, error) {
	chirp, err := cfg.db.GetChirpByID(context.Background(), chirpID)
	if err != nil {
		return Chirp{}, err
	}
	return Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserID:   chirp.UserID,
	}, nil
}

// delete chirp by ID and user ID from database
func (cfg *apiConfig) deleteChirpByID(chirpID, userID uuid.UUID) error {
	err := cfg.db.DeleteChirpByID(context.Background(), database.DeleteChirpByIDParams{
		ID:     chirpID,
		UserID: userID,
	})
	return err
}

// add refresh token to database
func (cfg *apiConfig) createRefreshToken(token string, userID uuid.UUID, expiresAt time.Time) (RefreshToken, error) {
	refreshToken, err := cfg.db.CreateRefreshToken(context.Background(), database.CreateRefreshTokenParams{
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return RefreshToken{}, err
	}

	var revokedAt *time.Time
	if refreshToken.RevokedAt.Valid {
		revokedAt = &refreshToken.RevokedAt.Time
	}

	return RefreshToken{
		Token:     refreshToken.Token,
		CreatedAt: refreshToken.CreatedAt,
		UpdatedAt: refreshToken.UpdatedAt,
		UserID:    refreshToken.UserID,
		ExpiresAt: refreshToken.ExpiresAt,
		RevokedAt: revokedAt,
	}, nil
}


func main() {
	// Load environment variables from .env
    err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file")
    }

    // Get environment variables
    dbURL := os.Getenv("DB_URL")
	platform := os.Getenv("PLATFORM")
	secretKey := os.Getenv("JWT_SECRET_KEY")
	polkaKey := os.Getenv("POLKA_KEY")

	//Open database connection
	db, err := sql.Open("postgres", dbURL)

	// Check if the connection is successful
	if err != nil {
		log.Fatal("Error connecting to the database: ", err)
	}

	dbQueries := database.New(db)

	const port = "8080"
	
	// Create an instance of apiConfig
	apiCfg := apiConfig{
		db: dbQueries,
		secretKey: secretKey,
		polkaKey: polkaKey,
	}

	// Create a new ServeMux
	mux := http.NewServeMux()

	// Create the file server
	fileServer := http.FileServer(http.Dir("."))

	// Register the file server with middleware on /app/
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(
		http.StripPrefix("/app", fileServer),
	))

	
	// ENDPOINTS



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

	// Health endpoint
	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Create Chirp endpoint
	mux.HandleFunc("POST /api/chirps", func(w http.ResponseWriter, r *http.Request) {
		// Check for Authorization header
		bearerToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			http.Error(w, "Missing Authorization header", http.StatusUnauthorized)
			return
		}
		validatedUserID, err := auth.ValidateJWT(bearerToken, apiCfg.secretKey)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Decode JSON request body
		decoder := json.NewDecoder(r.Body)

		var req chirpRequest
		err = decoder.Decode(&req)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(chirpResponse{
				Error: "Invalid JSON",
			})
			return
		}

		// Validate chirp length (maximum 140 characters)
		if len(req.Body) > 140 {
			w.Header().Set("Content-Type", "application/json")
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

		createdChirp, err := apiCfg.createChirp(req.Body, validatedUserID)

		if err != nil {
			log.Printf("Failed to create chirp: %v", err)
			http.Error(w, "Failed to create chirp", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(createdChirp)
	})

	// Create Access Token from Refresh Token endpoint
	mux.HandleFunc("POST /api/refresh", func(w http.ResponseWriter, r *http.Request) {
		// Check for Authorization header
		refreshToken, err := bearerToken(r)
		if err != nil {
			http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
			return
		}

		// Validate the refresh token - check if it exists in the database and is not expired or revoked
		dbRefreshToken, err := apiCfg.db.GetRefreshToken(r.Context(), refreshToken)
		if err != nil {
			log.Printf("Failed to get refresh token: %v", err)
			http.Error(w, "Invalid refresh token", http.StatusUnauthorized)
			return
		}
		if dbRefreshToken.RevokedAt.Valid {
			http.Error(w, "Refresh token has been revoked", http.StatusUnauthorized)
			return
		}
		if time.Now().After(dbRefreshToken.ExpiresAt) {
			http.Error(w, "Refresh token has expired", http.StatusUnauthorized)
			return
		}

		// generate a new access token for the user associated with the refresh token
		token, err := auth.MakeJWT(dbRefreshToken.UserID, apiCfg.secretKey, time.Hour)
		if err != nil {
			log.Printf("Failed to create access token: %v", err)
			http.Error(w, "failed to create access token", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"token": token})
	})

	// Revoke refresh token endpoint
	mux.HandleFunc("POST /api/revoke", func(w http.ResponseWriter, r *http.Request) {
		// Check for Authorization header
		refreshToken, err := bearerToken(r)
		if err != nil {
			http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
			return
		}

		// Validate the refresh token - check if it exists in the database
		_, err = apiCfg.db.GetRefreshToken(r.Context(), refreshToken)
		if err != nil {
			log.Printf("Failed to get refresh token: %v", err)
			http.Error(w, "Invalid refresh token", http.StatusUnauthorized)
			return
		}

		// Revoke the refresh token by setting the revoked_at timestamp
		err = apiCfg.db.RevokeRefreshToken(r.Context(), refreshToken)
		if err != nil {
			log.Printf("Failed to revoke refresh token: %v", err)
			http.Error(w, "Failed to revoke refresh token", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})

	// Get all chirps endpoint
	mux.HandleFunc("GET /api/chirps", func(w http.ResponseWriter, r *http.Request) {
		authorIDStr := r.URL.Query().Get("author_id")
		sortDir := r.URL.Query().Get("sort")
		if sortDir != "asc" && sortDir != "desc" && sortDir != "" {
			sortDir = "asc"
		}

		var dbChirps []database.Chirp
    	var err error

		if authorIDStr != "" {
			authorID, parseErr := uuid.Parse(authorIDStr)
			if parseErr != nil {
				http.Error(w, "Invalid author ID", http.StatusBadRequest)
				return
			}
			if sortDir == "desc" {
				dbChirps, err = apiCfg.db.GetChirpsByUserIDDesc(r.Context(), authorID)
			} else {
				dbChirps, err = apiCfg.db.GetChirpsByUserIDAsc(r.Context(), authorID)
			}
		} else {
			if sortDir == "desc" {
				dbChirps, err = apiCfg.db.GetAllChirpsDesc(r.Context())
			} else {
				dbChirps, err = apiCfg.db.GetAllChirpsAsc(r.Context())
			}
		}

		if err != nil {
			log.Printf("Failed to get chirps: %v", err)
			http.Error(w, "Failed to get chirps", http.StatusInternalServerError)
			return
		}

		chirps := make([]Chirp, 0, len(dbChirps))
		for _, c := range dbChirps {
			chirps = append(chirps, Chirp{
				ID:        c.ID,
				CreatedAt: c.CreatedAt,
				UpdatedAt: c.UpdatedAt,
				Body:      c.Body,
				UserID:    c.UserID,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(chirps)
	})

	// Get chirp by ID endpoint
	mux.HandleFunc("GET /api/chirps/{chirpID}", func(w http.ResponseWriter, r *http.Request) {
		chirpID, err := uuid.Parse(r.PathValue("chirpID"))
		if err != nil {
			http.Error(w, "Invalid chirp ID", http.StatusBadRequest)
			return
		}

		dbChirp, err := apiCfg.db.GetChirpByID(r.Context(), chirpID)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			log.Printf("Failed to get chirp: %v", err)
			http.Error(w, "Failed to get chirp", http.StatusInternalServerError)
			
			return
		}

		chirp := Chirp{
			ID:        dbChirp.ID,
			CreatedAt: dbChirp.CreatedAt,
			UpdatedAt: dbChirp.UpdatedAt,
			Body:      dbChirp.Body,
			UserID:    dbChirp.UserID,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(chirp)
	})

	// Delete chirp by ID endpoint
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", func(w http.ResponseWriter, r *http.Request) {
		// Check for Authorization header
		bearerToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			http.Error(w, "Missing Authorization header", http.StatusUnauthorized)
			return
		}
		// Validate the JWT and get the user ID
		validatedUserID, err := auth.ValidateJWT(bearerToken, apiCfg.secretKey)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}
		// Parse the chirp ID from the URL path
		chirpID, err := uuid.Parse(r.PathValue("chirpID"))
		if err != nil {
			http.Error(w, "Invalid chirp ID", http.StatusBadRequest)
			return
		}
		// Check if the chirp exists and belongs to the authenticated user
		chirp, err := apiCfg.getChirpByID(chirpID)
		if err != nil {
			log.Printf("Failed to get chirp: %v", err)
			http.Error(w, "Chirp not found", http.StatusNotFound)
			return
		}
		if chirp.UserID != validatedUserID {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		// Delete the chirp
		err = apiCfg.deleteChirpByID(chirpID, validatedUserID)
		if err != nil {
			log.Printf("Failed to delete chirp: %v", err)
			http.Error(w, "Failed to delete chirp", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})

	// Reset hits endpoint
	mux.HandleFunc("POST /admin/reset", func(w http.ResponseWriter, r *http.Request) {

		if platform != "dev" {
			http.Error(w, "Reset endpoint is only available in dev environment", http.StatusForbidden)
			return
		}
		//delete all users from database
		err := apiCfg.db.DeleteAllUsers(r.Context())
		if err != nil {
			log.Printf("Failed to delete users: %v", err)
			http.Error(w, "Failed to delete users", http.StatusInternalServerError)
			return
		}
		//delete all chirps from database
		err = apiCfg.db.DeleteAllChirps(r.Context())
		if err != nil {
			log.Printf("Failed to delete chirps: %v", err)
			http.Error(w, "Failed to delete chirps", http.StatusInternalServerError)
			return
		}
		//delete all refresh tokens from database
		err = apiCfg.db.DeleteAllRefreshTokens(r.Context())
		if err != nil {
			log.Printf("Failed to delete refresh tokens: %v", err)
			http.Error(w, "Failed to delete refresh tokens", http.StatusInternalServerError)
			return
		}

		apiCfg.fileserverHits.Store(0)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hits reset to 0"))
	})

	// Create user endpoint
	mux.HandleFunc("POST /api/users", func(w http.ResponseWriter, r *http.Request) {
		// Decode JSON request body
		decoder := json.NewDecoder(r.Body)
		var req createUserRequest
		err := decoder.Decode(&req)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		hashed, err := auth.HashPassword(req.Password)
		if err != nil {
			log.Printf("Failed to hash password: %v", err)
			http.Error(w, "Failed to hash password", http.StatusInternalServerError)
			return
		}
		createdUser, err := apiCfg.createUser(req.Email, hashed)
		if err != nil {
			log.Printf("Failed to create user: %v", err)
			http.Error(w, "Failed to create user", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(createdUser)

	})

	// Log in user endpoint
	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		// Decode JSON request body
		decoder := json.NewDecoder(r.Body)
		var req loginUserRequest
		err := decoder.Decode(&req)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		// Check if user exists and password is correct
		user, err := apiCfg.db.GetUserByEmail(r.Context(), req.Email)
		if err != nil {
			log.Printf("Failed to get user: %v", err)
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		isMatch, err := auth.CheckPasswordHash(req.Password, user.HashedPassword)
		if err != nil {
			log.Printf("Failed to check password hash: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		if !isMatch {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		// ACCESS TOKEN
		accessTokenDefaultExpiresIn := 3600 // 1 hour in seconds
		
		if req.ExpiresIn != nil {
			if *req.ExpiresIn <= 0 {
				http.Error(w, "expires_in_seconds must be a positive integer", http.StatusBadRequest)
				return
			}
			if *req.ExpiresIn > accessTokenDefaultExpiresIn {
				req.ExpiresIn = &accessTokenDefaultExpiresIn
			}
		} else {
			req.ExpiresIn = &accessTokenDefaultExpiresIn
		}
		token, err := auth.MakeJWT(user.ID, apiCfg.secretKey, time.Duration(*req.ExpiresIn)*time.Second)
		if err != nil {
			log.Printf("Failed to create JWT: %v", err)
			http.Error(w, "Failed to create JWT", http.StatusInternalServerError)
			return
		}

		// REFRESH TOKEN

		// Generate a refresh token and store it in the database
		refreshTokenDefaultExpiresIn := 5184000 // 60 days in seconds
		refreshTokenExpiresAt := time.Now().Add(time.Duration(refreshTokenDefaultExpiresIn) * time.Second)
		refreshToken, err := apiCfg.createRefreshToken(auth.MakeRefreshToken(), user.ID, refreshTokenExpiresAt)
		if err != nil {
			log.Printf("Failed to create refresh token: %v", err)
			http.Error(w, "Failed to create refresh token", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(userResponse{
			ID:        user.ID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
			Email:     user.Email,
			Token:     token,
			RefreshToken: refreshToken.Token,
			IsChirpyRed: user.IsChirpyRed,
		})
	})

	// Update user endpoint
	mux.HandleFunc("PUT /api/users", func(w http.ResponseWriter, r *http.Request){
		// Check for Authorization header
		bearerToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			http.Error(w, "Missing Authorization header", http.StatusUnauthorized)
			return
		}
		// Validate the JWT and get the user ID
		validatedUserID, err := auth.ValidateJWT(bearerToken, apiCfg.secretKey)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Decode JSON request body
		decoder := json.NewDecoder(r.Body)
		var req loginUserRequest
		err = decoder.Decode(&req)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}


		newEmail := req.Email

		// Hash the new password
		newHashedPassword, err := auth.HashPassword(req.Password)
		if err != nil {
			log.Printf("Failed to hash password: %v", err)
			http.Error(w, "Failed to hash password", http.StatusInternalServerError)
			return
		}
		updatedUser, err := apiCfg.updateUserEmailAndPassword(validatedUserID, newEmail, newHashedPassword)
		if err != nil {
			log.Printf("Failed to update user: %v", err)
			http.Error(w, "Failed to update user", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(updatedUser)

	})

	// Webhook endpoint
	mux.HandleFunc("POST /api/polka/webhooks", func(w http.ResponseWriter, r *http.Request) {
		// Decode JSON request body
		var req webhookRequest
		decoder := json.NewDecoder(r.Body)
		err := decoder.Decode(&req)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		// Get API key from headers and compare with the one in .env
		apiKey, err := auth.GetAPIKey(r.Header)
		if err != nil {
			http.Error(w, "Invalid API key", http.StatusUnauthorized)
			return
		}
		if apiKey != apiCfg.polkaKey {
			http.Error(w, "Invalid API key", http.StatusUnauthorized)
			return
		}

		// Process the webhook event
		if req.Event != "user.upgraded" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		userID, err := uuid.Parse(req.Data.UserID)
		if err != nil {
			http.Error(w, "Invalid user ID", http.StatusBadRequest)
			return
		}
		
		_, err = apiCfg.upgradeUserToRed(r.Context(), userID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "User not found", http.StatusNotFound)
				return
			}
			log.Printf("Failed to upgrade user to Chirpy Red: %v", err)
			http.Error(w, "Failed to upgrade user", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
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
