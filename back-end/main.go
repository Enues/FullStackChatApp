package main

import (
	"chatApp/database"
	"chatApp/handlers"
	"chatApp/origin"
	"net/http"

	_ "github.com/lib/pq"
)

// go: embed static/app

func main() {
	conn := database.GetDBConnection()
	defer conn.Close()

	mux := http.NewServeMux()
	//serve static files directly
	// mux.Handle("/static/app/", http.StripPrefix("/static/app/", http.FileServer(http.Dir("./static/app"))))
	//if request is to website return the files
	mux.HandleFunc("/", handlers.Spa)
	//if request is to the api to send

	//api to log in and create new user
	mux.HandleFunc("/api/v1/login", handlers.LogIn)

	//handler to make sure user is logged in
	mux.HandleFunc("/api/v1/auth", handlers.Auth)

	//handler to return user data GET
	mux.HandleFunc("/api/v1/user", handlers.UserData)

	//handler to create new room and return room id
	mux.HandleFunc("/api/v1/room", handlers.CreateRoom)

	//handler to join a room
	mux.HandleFunc("/api/v1/chat", handlers.JoinRoom)
	//chat users GET METHOD
	mux.HandleFunc("/api/v1/chat/members", handlers.GetUsers)

	//new SignIn api
	mux.HandleFunc("POST /api/v2/signin", handlers.NewSignIn)
	//new LogIn api
	mux.HandleFunc("POST /api/v2/login", handlers.NewLogIn)

	http.ListenAndServe(":5000", sameOriginMiddleware(mux))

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
