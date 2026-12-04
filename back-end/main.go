package main

import (
	"chatApp/database"
	"chatApp/handlers"
	"chatApp/origin"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	conn := database.GetDBConnection()
	if conn != nil {
		defer conn.Close()
	}

	// Ensure uploads directory exists for profile pictures.
	if err := os.MkdirAll("uploads", 0755); err != nil {
		log.Printf("failed to create uploads directory: %v", err)
	}

	mux := http.NewServeMux()

	// Serve uploaded profile images at /uploads/ without directory listings.
	mux.HandleFunc("/uploads/", handlers.ServeUploads)

	// Serve the SPA
	mux.HandleFunc("/", handlers.Spa)

	// API v1
	mux.HandleFunc("/api/v1/login", handlers.LogIn)
	mux.HandleFunc("/api/v1/auth", handlers.Auth)
	mux.HandleFunc("/api/v1/user", handlers.UserData)
	mux.HandleFunc("/api/v1/room", handlers.CreateRoom)
	mux.HandleFunc("/api/v1/room/exists", handlers.RoomExists)
	mux.HandleFunc("/api/v1/chat", handlers.JoinRoom)
	mux.HandleFunc("/api/v1/chat/members", handlers.GetUsers)

	// API v2
	mux.HandleFunc("POST /api/v2/signin", handlers.NewSignIn)
	mux.HandleFunc("POST /api/v2/login", handlers.NewLogIn)

	log.Println("Server listening on :5000")
	log.Fatal(http.ListenAndServe(":5000", sameOriginMiddleware(mux)))
}

func sameOriginMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestOrigin := r.Header.Get("Origin")
		if requestOrigin != "" && !origin.IsAllowed(requestOrigin, r, nil) {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
