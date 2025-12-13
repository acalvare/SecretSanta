package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"secret-santa/internal/auth"
	"secret-santa/internal/db"
	"secret-santa/internal/handlers"
	"secret-santa/internal/middleware"

	"github.com/go-chi/chi/v5"
	chi_middleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	handler := slog.NewJSONHandler(os.Stdout, nil)
	logger := slog.New(handler)
	slog.SetDefault(logger)

	slog.Info("Starting Secret Santa Server...")

	// Connect to Database
	database, err := db.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()
	log.Println("Connected to database successfully")

	// Run Migrations
	if err := db.RunMigrations(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Init OAuth
	auth.InitOAuth()

	// Setup Router
	r := chi.NewRouter()

	// Middleware
	r.Use(chi_middleware.Logger)
	r.Use(chi_middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://127.0.0.1:5173", "http://localhost:3000", os.Getenv("FRONTEND_URL")}, // Allow frontend
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Handlers
	authHandler := handlers.NewAuthHandler(database)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// Auth Routes
	r.Get("/auth/google/login", authHandler.HandleLogin)
	r.Get("/auth/google/callback", authHandler.HandleCallback)
	r.Get("/auth/logout", authHandler.Logout)

	// User Routes
	r.Route("/api/user", func(r chi.Router) {
		r.Use(middleware.EnsureAuth)
		r.Get("/me", authHandler.GetMe)
		r.Post("/address", authHandler.UpdateAddress)
	})

	// Event Routes
	eventHandler := handlers.NewEventHandler(database)
	voteHandler := handlers.NewVoteHandler(database)
	
	r.Route("/api/events", func(r chi.Router) {
		r.Use(middleware.EnsureAuth)
		r.Post("/", eventHandler.CreateEvent)
		r.Get("/", eventHandler.ListEvents)
		r.Get("/{id}", eventHandler.GetEvent)
		r.Post("/{id}/status", eventHandler.UpdateStatus)
		r.Post("/{id}/gift", eventHandler.UploadGift)
		r.Post("/join", eventHandler.JoinEvent)
		
		// Voting
		r.Post("/{id}/vote", voteHandler.SubmitPresentVote)
		r.Post("/{id}/guess", voteHandler.SubmitGuess)
		r.Get("/{id}/results", voteHandler.GetResults)
	})

	// Public or Auth routes for invites? 
	// GetInviteInfo should probably be public or require auth? 
	// User story 9: "As an unregistered member if I click on an invite link... account creation page...".
	// So simpler flow: Frontend hits /api/invites/{code} -> check if valid.
	// If valid, show login/register.
	// So GetInviteInfo should be PUBLIC.
	
	r.Get("/api/invites/{code}", eventHandler.GetInviteInfo)
	
	// Dev Mode Routes
	if os.Getenv("APP_ENV") == "development" {
		log.Println("Dev Mode: Enabled")
		go func() {
			// context.Background() is fine here
			if err := authHandler.SeedDevUsers(context.Background()); err != nil {
				log.Printf("Failed to seed dev users: %v", err)
			} else {
				log.Println("Dev users seeded")
			}
		}()
		r.Get("/auth/dev/users", authHandler.ListDevUsers)
		r.Post("/auth/dev/login/{id}", authHandler.DevLogin)
	}

	// Static Files (Uploads)
	// Serve from ./uploads, mapped to /static/uploads
	workDir, _ := os.Getwd()
	filesDir := http.Dir(filepath.Join(workDir, "uploads"))
	r.Handle("/static/uploads/*", http.StripPrefix("/static/uploads", http.FileServer(filesDir)))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server listening on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
