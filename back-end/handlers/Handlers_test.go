package handlers

import (
	"bytes"
	"chatApp/services"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestWebSocketRejectsSeparateViteOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		connection, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			_ = connection.Close()
		}
	}))
	defer server.Close()

	requestHeader := http.Header{"Origin": []string{"http://localhost:5173"}}
	connection, response, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), requestHeader)
	if err == nil {
		_ = connection.Close()
		t.Fatal("expected separate Vite origin to be rejected")
	}
	if response == nil || response.StatusCode != http.StatusForbidden {
		t.Fatalf("expected HTTP %d for separate origin, got %#v", http.StatusForbidden, response)
	}
}

func TestWebSocketRejectsUnlistedOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		connection, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			_ = connection.Close()
		}
	}))
	defer server.Close()

	requestHeader := http.Header{"Origin": []string{"https://attacker.example"}}
	connection, response, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), requestHeader)
	if err == nil {
		_ = connection.Close()
		t.Fatal("expected unlisted origin to be rejected")
	}
	if response == nil || response.StatusCode != http.StatusForbidden {
		t.Fatalf("expected HTTP %d for unlisted origin, got %#v", http.StatusForbidden, response)
	}
}

func TestWebSocketAllowsSameOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		connection, err := upgrader.Upgrade(w, r, nil)
		if err == nil {
			_ = connection.Close()
		}
	}))
	defer server.Close()

	requestHeader := http.Header{"Origin": []string{server.URL}}
	connection, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http"), requestHeader)
	if err != nil {
		t.Fatalf("expected same-origin request to upgrade, got %v", err)
	}
	_ = connection.Close()
}

func TestRoomLifecycleAndWebSocketChatAndMembers(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/login", LogIn)
	mux.HandleFunc("/api/v1/auth", Auth)
	mux.HandleFunc("/api/v1/user", UserData)
	mux.HandleFunc("/api/v1/room", CreateRoom)
	mux.HandleFunc("/api/v1/room/exists", RoomExists)
	mux.HandleFunc("/api/v1/chat", JoinRoom)
	mux.HandleFunc("/api/v1/chat/members", GetUsers)

	server := httptest.NewServer(mux)
	defer server.Close()

	// 1. Login via v1 and capture session cookie.
	loginResp, err := http.Post(server.URL+"/api/v1/login", "application/json", strings.NewReader(`{"name":"Alice"}`))
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on login, got %d", loginResp.StatusCode)
	}

	var sessionCookie *http.Cookie
	for _, c := range loginResp.Cookies() {
		if c.Name == "session_id" {
			sessionCookie = c
			break
		}
	}
	if sessionCookie == nil || !sessionCookie.HttpOnly {
		t.Fatalf("expected HttpOnly session_id cookie, got %#v", sessionCookie)
	}

	// 2. Verify Auth and UserData.
	authReq, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/auth", nil)
	authReq.AddCookie(sessionCookie)
	authResp, err := http.DefaultClient.Do(authReq)
	if err != nil {
		t.Fatalf("auth request failed: %v", err)
	}
	authResp.Body.Close()
	if authResp.StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202 from /api/v1/auth, got %d", authResp.StatusCode)
	}

	// 3. Create room and verify RoomExists (valid vs missing).
	createReq, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/room", nil)
	createReq.AddCookie(sessionCookie)
	createResp, err := http.DefaultClient.Do(createReq)
	if err != nil {
		t.Fatalf("create room failed: %v", err)
	}
	var roomBody map[string]string
	if err := json.NewDecoder(createResp.Body).Decode(&roomBody); err != nil {
		t.Fatalf("failed to decode room_id: %v", err)
	}
	createResp.Body.Close()
	roomID := roomBody["room_id"]
	if roomID == "" {
		t.Fatal("expected non-empty room_id")
	}

	existsReq, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/room/exists?room_id="+roomID, nil)
	existsReq.AddCookie(sessionCookie)
	existsResp, err := http.DefaultClient.Do(existsReq)
	if err != nil {
		t.Fatalf("room exists request failed: %v", err)
	}
	existsResp.Body.Close()
	if existsResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for existing room, got %d", existsResp.StatusCode)
	}

	missingReq, _ := http.NewRequest(http.MethodGet, server.URL+"/api/v1/room/exists?room_id=nonexistent", nil)
	missingReq.AddCookie(sessionCookie)
	missingResp, err := http.DefaultClient.Do(missingReq)
	if err != nil {
		t.Fatalf("missing room check failed: %v", err)
	}
	missingResp.Body.Close()
	if missingResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for nonexistent room, got %d", missingResp.StatusCode)
	}

	// 4. Connect chat & member WebSockets.
	wsHeaders := http.Header{
		"Origin": []string{server.URL},
		"Cookie": []string{sessionCookie.Name + "=" + sessionCookie.Value},
	}
	wsBase := "ws" + strings.TrimPrefix(server.URL, "http")

	membersConn, _, err := websocket.DefaultDialer.Dial(wsBase+"/api/v1/chat/members?room_id="+roomID, wsHeaders)
	if err != nil {
		t.Fatalf("members websocket dial failed: %v", err)
	}
	defer membersConn.Close()

	chatConn, _, err := websocket.DefaultDialer.Dial(wsBase+"/api/v1/chat?room_id="+roomID, wsHeaders)
	if err != nil {
		t.Fatalf("chat websocket dial failed: %v", err)
	}
	defer chatConn.Close()

	// Members socket should receive a snapshot containing Alice.
	membersConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	foundAlice := false
	for i := 0; i < 3; i++ {
		_, data, err := membersConn.ReadMessage()
		if err != nil {
			t.Fatalf("failed reading members message: %v", err)
		}
		var payload struct {
			Members []struct {
				Name string `json:"name"`
			} `json:"members"`
		}
		if err := json.Unmarshal(data, &payload); err != nil {
			t.Fatalf("invalid members json: %v", err)
		}
		for _, m := range payload.Members {
			if m.Name == "Alice" {
				foundAlice = true
			}
		}
		if foundAlice {
			break
		}
	}
	if !foundAlice {
		t.Fatal("expected Alice in members broadcast")
	}

	// 5. Send malformed JSON (must be ignored) followed by a message attempting name spoofing.
	if err := chatConn.WriteMessage(websocket.TextMessage, []byte("not-json")); err != nil {
		t.Fatalf("failed writing malformed message: %v", err)
	}
	if err := chatConn.WriteMessage(websocket.TextMessage, []byte(`{"message":"hello world","name":"Spoofed"}`)); err != nil {
		t.Fatalf("failed writing chat message: %v", err)
	}

	chatConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, msgBytes, err := chatConn.ReadMessage()
	if err != nil {
		t.Fatalf("failed reading broadcast message: %v", err)
	}
	var got struct {
		Message string `json:"message"`
		Name    string `json:"name"`
	}
	if err := json.Unmarshal(msgBytes, &got); err != nil {
		t.Fatalf("failed decoding broadcast json: %v", err)
	}
	if got.Message != "hello world" || got.Name != "Alice" {
		t.Fatalf("expected {hello world, Alice}, got %+v", got)
	}
}

func TestSpaReturns404ForUnknownApiRoutes(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://chat.example/api/v1/does-not-exist", nil)
	rec := httptest.NewRecorder()
	Spa(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown /api/ route, got %d", rec.Code)
	}
}

func TestServeUploadsRejectsDirectoryAndTraversal(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll("./uploads", 0755); err != nil {
		t.Fatalf("failed creating uploads dir: %v", err)
	}
	tmpFile := filepath.Join("./uploads", "test_avatar_check.png")
	if err := os.WriteFile(tmpFile, []byte("fake"), 0644); err != nil {
		t.Fatalf("failed creating temp upload: %v", err)
	}

	// Directory listing should 404
	dirReq := httptest.NewRequest(http.MethodGet, "http://chat.example/uploads/", nil)
	dirRec := httptest.NewRecorder()
	ServeUploads(dirRec, dirReq)
	if dirRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for /uploads/ directory listing, got %d", dirRec.Code)
	}

	// Traversal should 404
	travReq := httptest.NewRequest(http.MethodGet, "http://chat.example/uploads/../go.mod", nil)
	travRec := httptest.NewRecorder()
	ServeUploads(travRec, travReq)
	if travRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for traversal path, got %d", travRec.Code)
	}

	// Valid file should 200 with nosniff
	okReq := httptest.NewRequest(http.MethodGet, "http://chat.example/uploads/test_avatar_check.png", nil)
	okRec := httptest.NewRecorder()
	ServeUploads(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid uploaded file, got %d", okRec.Code)
	}
	if okRec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected X-Content-Type-Options: nosniff, got %q", okRec.Header().Get("X-Content-Type-Options"))
	}
}

type nopSeekReadCloser struct {
	*bytes.Reader
}

func (nopSeekReadCloser) Close() error { return nil }

func TestSignInRejectsNonImageUpload(t *testing.T) {
	htmlPayload := nopSeekReadCloser{bytes.NewReader([]byte("<html><script>alert(1)</script></html>"))}
	err := services.SignInNewUser("attacker", htmlPayload)
	if !errors.Is(err, services.ErrInvalidImage) {
		t.Fatalf("expected ErrInvalidImage for HTML payload, got %v", err)
	}
}
