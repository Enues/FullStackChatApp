package handlers

import (
	"chatApp/origin"
	"chatApp/repository"
	"chatApp/services"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/gorilla/websocket"
)

const (
	socketBufferSize  = 1024
	messageBufferSize = 256
	clientSendBuffer  = 64
)

var upgrader = &websocket.Upgrader{
	ReadBufferSize:  socketBufferSize,
	WriteBufferSize: messageBufferSize,
	CheckOrigin:     checkWebSocketOrigin,
}

func checkWebSocketOrigin(r *http.Request) bool {
	return origin.IsAllowed(r.Header.Get("Origin"), r, nil)
}

// --- Thread-safe session and room stores ---

var (
	sessions   = make(map[string]*repository.User)
	sessionsMu sync.RWMutex

	rooms   = make(map[string]*repository.Room)
	roomsMu sync.RWMutex
)

func getSession(sessionID string) (*repository.User, bool) {
	sessionsMu.RLock()
	defer sessionsMu.RUnlock()
	u, ok := sessions[sessionID]
	return u, ok
}

func setSession(sessionID string, user *repository.User) {
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	sessions[sessionID] = user
}

func getRoom(roomID string) (*repository.Room, bool) {
	roomsMu.RLock()
	defer roomsMu.RUnlock()
	r, ok := rooms[roomID]
	return r, ok
}

func setRoom(roomID string, room *repository.Room) {
	roomsMu.Lock()
	defer roomsMu.Unlock()
	rooms[roomID] = room
}

func isHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	proto := r.Header.Get("X-Forwarded-Proto")
	if proto == "" {
		return false
	}
	first := strings.TrimSpace(strings.Split(proto, ",")[0])
	return strings.EqualFold(first, "https")
}

func newSessionCookie(r *http.Request, sessionID string) *http.Cookie {
	return &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isHTTPS(r),
	}
}

// --- Handlers ---

// ServeUploads serves uploaded profile images without allowing directory listings or traversal.
func ServeUploads(w http.ResponseWriter, r *http.Request) {
	relPath := strings.TrimPrefix(r.URL.Path, "/uploads/")
	if relPath == "" || strings.Contains(relPath, "/") || strings.Contains(relPath, "\\") || relPath == "." || relPath == ".." {
		http.NotFound(w, r)
		return
	}

	uploadsDir, err := filepath.Abs("./uploads")
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	targetPath := filepath.Join(uploadsDir, filepath.Clean(relPath))
	if !strings.HasPrefix(targetPath, uploadsDir+string(filepath.Separator)) {
		http.NotFound(w, r)
		return
	}

	info, err := os.Stat(targetPath)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFile(w, r, targetPath)
}

// Spa serves the built frontend SPA files.
func Spa(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		http.NotFound(w, r)
		return
	}

	staticDir, err := filepath.Abs("static/app")
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	cleanRel := strings.TrimPrefix(filepath.Clean("/"+r.URL.Path), "/")
	requestedData := filepath.Join(staticDir, cleanRel)

	if requestedData != staticDir && !strings.HasPrefix(requestedData, staticDir+string(filepath.Separator)) {
		http.NotFound(w, r)
		return
	}

	info, err := os.Stat(requestedData)

	// If file doesn't exist or is a directory, serve index.html for SPA routing.
	if err != nil || info.IsDir() {
		http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
		return
	}

	http.ServeFile(w, r, requestedData)
}

// Auth verifies if a user is logged in.
func Auth(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if _, ok := getSession(cookie.Value); ok {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	w.WriteHeader(http.StatusNotAcceptable)
}

// CreateRoom creates a new chat room (requires authentication).
func CreateRoom(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if _, ok := getSession(cookie.Value); !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	currentRoom := repository.CreateRoom()
	currentRoomId := strconv.FormatInt(currentRoom.Id, 10)

	roomsMu.Lock()
	for _, exists := rooms[currentRoomId]; exists; _, exists = rooms[currentRoomId] {
		currentRoom.Id++
		currentRoomId = strconv.FormatInt(currentRoom.Id, 10)
	}
	rooms[currentRoomId] = currentRoom
	roomsMu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"room_id": currentRoomId})
	fmt.Println("room has been served")
}

// RoomExists checks if a room ID exists (requires authentication).
func RoomExists(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	if _, ok := getSession(cookie.Value); !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	roomId := strings.TrimSpace(r.URL.Query().Get("room_id"))
	if roomId == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	if _, ok := getRoom(roomId); !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// UserData returns the authenticated user's name and profile picture.
func UserData(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	user, ok := getSession(cookie.Value)
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"name": user.Name,
		"pfp":  user.Pfp,
	})
}

// LogIn creates a temporary user session (v1 — no database, no sign-up required).
func LogIn(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var jsonBody map[string]string
	if err := json.Unmarshal(body, &jsonBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(jsonBody["name"])
	if name == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	newUser := repository.CreateUser()
	newUser.Name = name

	session_id := repository.CreateSession()
	setSession(session_id, newUser)

	fmt.Println("new user has been added", newUser.Name)

	http.SetCookie(w, newSessionCookie(r, session_id))
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

// JoinRoom upgrades to a WebSocket for chat messaging in a room.
func JoinRoom(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		fmt.Println("no cookie user failed to join room")
		w.WriteHeader(http.StatusNotFound)
		return
	}

	user, ok := getSession(cookie.Value)
	if !ok {
		fmt.Println("user not available fake cookie")
		w.WriteHeader(http.StatusNotAcceptable)
		return
	}

	roomId := strings.TrimSpace(r.URL.Query().Get("room_id"))
	if roomId == "" {
		fmt.Println("user tried sneak and put an empty id lol")
		w.WriteHeader(http.StatusNotAcceptable)
		return
	}

	currentRoom, ok := getRoom(roomId)
	if !ok {
		fmt.Println("room not available fake code room is", roomId)
		w.WriteHeader(http.StatusNotAcceptable)
		return
	}

	socket, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("while serving http:", err)
		return
	}

	// Create a per-connection ChatClient so multiple tabs don't share state.
	client := &repository.ChatClient{
		User: user,
		Send: make(chan []byte, clientSendBuffer),
		Room: currentRoom,
	}

	currentRoom.JoinChat <- client

	// WritePump runs in its own goroutine; ReadPump blocks this goroutine.
	go repository.ChatWritePump(client, socket)
	repository.ChatReadPump(client, socket)
}

// GetUsers upgrades to a WebSocket that receives room member list updates.
func GetUsers(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		fmt.Println("no cookie user failed to join room")
		w.WriteHeader(http.StatusNotFound)
		return
	}

	user, ok := getSession(cookie.Value)
	if !ok {
		fmt.Println("user not available fake cookie")
		w.WriteHeader(http.StatusNotAcceptable)
		return
	}

	roomId := strings.TrimSpace(r.URL.Query().Get("room_id"))
	if roomId == "" {
		fmt.Println("user tried sneak and put an empty id lol")
		w.WriteHeader(http.StatusNotAcceptable)
		return
	}

	currentRoom, ok := getRoom(roomId)
	if !ok {
		fmt.Println("room not available fake code room is", roomId)
		w.WriteHeader(http.StatusNotAcceptable)
		return
	}

	socket, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("while serving http:", err)
		return
	}

	// Create a per-connection MemberClient.
	client := &repository.MemberClient{
		User: user,
		Send: make(chan []byte, clientSendBuffer),
		Room: currentRoom,
	}

	currentRoom.JoinMembers <- client

	// WritePump runs in its own goroutine; ReadPump blocks this goroutine.
	go repository.MemberWritePump(client, socket)
	repository.MemberReadPump(client, socket)
}

// NewSignIn handles POST /api/v2/signin (register with name + profile image).
func NewSignIn(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		fmt.Println("[NewSignIn]failed to load the file and user name:", err)
		w.WriteHeader(http.StatusPreconditionFailed)
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		fmt.Println("[NewSignIn]empty name")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("image")
	if err != nil {
		fmt.Println("[NewSignIn]failed to load the file:", err)
		w.WriteHeader(http.StatusPreconditionFailed)
		return
	}
	defer file.Close()

	if err := services.SignInNewUser(name, file); err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidImage):
			http.Error(w, "invalid image format (PNG, JPEG, GIF, or WebP required)", http.StatusBadRequest)
		case errors.Is(err, repository.ErrUserAlreadyExists):
			http.Error(w, "user already exists", http.StatusConflict)
		case errors.Is(err, repository.ErrDatabaseUnavailable):
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
		default:
			fmt.Println("[NewSignIn]sign-up failed:", err)
			http.Error(w, "failed to create account", http.StatusInternalServerError)
		}
		return
	}

	fmt.Println("[NewSignIn]user signed in successfully")
	w.WriteHeader(http.StatusOK)
}

// NewLogIn handles POST /api/v2/login (login with name, requires prior sign-up).
func NewLogIn(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var jsonBody map[string]string
	if err := json.Unmarshal(body, &jsonBody); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	name := strings.TrimSpace(jsonBody["name"])
	if name == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	userData, err := services.VerifyIfUserIsSignedUp(name)
	if err != nil {
		if errors.Is(err, repository.ErrDatabaseUnavailable) {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		http.Error(w, "failed to verify user", http.StatusInternalServerError)
		return
	}
	if userData == nil {
		fmt.Println("[NewLogIn] user doesn't exist")
		w.WriteHeader(http.StatusNotFound)
		return
	}

	newUser := repository.CreateUser()
	newUser.Name = userData.Name
	newUser.Pfp = userData.Pfp

	session_id := repository.CreateSession()
	setSession(session_id, newUser)

	fmt.Println("new user has been added", newUser.Name, "user pfp is", newUser.Pfp)

	http.SetCookie(w, newSessionCookie(r, session_id))
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}
