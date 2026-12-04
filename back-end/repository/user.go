package repository

import (
	"chatApp/database"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/lib/pq"
)

var (
	ErrDatabaseUnavailable = errors.New("database unavailable")
	ErrUserAlreadyExists   = errors.New("user already exists")
)

type incomingChatMessage struct {
	Message string `json:"message"`
}

type outgoingChatMessage struct {
	Message string `json:"message"`
	Name    string `json:"name"`
	Pfp     string `json:"pfp"`
}

const (
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer.
	maxMessageSize = 4096
)

type User struct {
	Id   int64  `json:"id"`
	Name string `json:"name"`
	Pfp  string `json:"pfp"`
}

func CreateUser() *User {
	return &User{
		Id: rand.Int64N(math.MaxInt64),
	}
}

// --- ChatClient read/write pumps ---

// ChatReadPump reads messages from the WebSocket and forwards them to the room.
// It runs in the caller's goroutine (blocking). When it returns the client is
// unregistered from the room.
func ChatReadPump(client *ChatClient, conn *websocket.Conn) {
	defer func() {
		client.Room.LeaveChat <- client
		conn.Close()
	}()

	conn.SetReadLimit(maxMessageSize)
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				fmt.Println("ChatReadPump error for user", client.User.Name, ":", err)
			}
			return
		}
		conn.SetReadDeadline(time.Now().Add(pongWait))

		var incoming incomingChatMessage
		if err := json.Unmarshal(msg, &incoming); err != nil {
			continue
		}
		trimmed := strings.TrimSpace(incoming.Message)
		if trimmed == "" {
			continue
		}

		payload, err := json.Marshal(outgoingChatMessage{
			Message: trimmed,
			Name:    client.User.Name,
			Pfp:     client.User.Pfp,
		})
		if err != nil {
			continue
		}

		client.Room.NewMessage <- payload
	}
}

// ChatWritePump writes messages from client.Send to the WebSocket.
// It also sends periodic pings to detect dead connections.
func ChatWritePump(client *ChatClient, conn *websocket.Conn) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		conn.Close()
	}()

	for {
		select {
		case msg, ok := <-client.Send:
			conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Channel closed by room.
				conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				fmt.Println("ChatWritePump write error for user", client.User.Name, ":", err)
				return
			}
		case <-ticker.C:
			conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// --- MemberClient read/write pumps ---

// MemberReadPump reads from the WebSocket so we detect client disconnects.
// Member clients don't send meaningful data, but we need a read loop to
// receive close frames and pong responses.
func MemberReadPump(client *MemberClient, conn *websocket.Conn) {
	defer func() {
		client.Room.LeaveMembers <- client
		conn.Close()
	}()

	conn.SetReadLimit(512)
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			return
		}
	}
}

// MemberWritePump writes member list updates and pings to the WebSocket.
func MemberWritePump(client *MemberClient, conn *websocket.Conn) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		conn.Close()
	}()

	for {
		select {
		case msg, ok := <-client.Send:
			conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				fmt.Println("MemberWritePump write error for user", client.User.Name, ":", err)
				return
			}
		case <-ticker.C:
			conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// --- Database helpers ---

// store user in the database
func SaveUserInDB(name, url string) error {
	conn := database.GetDBConnection()
	if conn == nil {
		fmt.Println("SaveUserInDB: no database connection")
		return ErrDatabaseUnavailable
	}

	transaction, err := conn.Begin()
	if err != nil {
		fmt.Println("SaveUserInDB: failed to begin transaction:", err)
		return err
	}
	defer transaction.Rollback() // no-op after successful Commit

	var id int
	err = transaction.QueryRow(
		"INSERT INTO profiles(profile_url) VALUES($1) RETURNING profile_id",
		url,
	).Scan(&id)

	if err != nil {
		fmt.Println("failed to insert new profile:", err)
		return err
	}

	_, err = transaction.Exec(
		"INSERT INTO users(user_name , profile_id) VALUES($1, $2)",
		name,
		id,
	)

	if err != nil {
		fmt.Println("failed to insert new user:", err)
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return ErrUserAlreadyExists
		}
		return err
	}

	if err = transaction.Commit(); err != nil {
		fmt.Println("SaveUserInDB: commit failed:", err)
		return err
	}

	return nil
}

type UserNameAndPfp struct {
	Name string
	Pfp  string
}

func VerifyIfUserIsSignedUp(name string) (*UserNameAndPfp, error) {
	conn := database.GetDBConnection()
	if conn == nil {
		fmt.Println("VerifyIfUserIsSignedUp: no database connection")
		return nil, ErrDatabaseUnavailable
	}

	var temp UserNameAndPfp
	err := conn.QueryRow("SELECT users.user_name, profiles.profile_url "+
		"FROM users "+
		"JOIN profiles ON users.profile_id = profiles.profile_id "+
		"WHERE users.user_name = $1 ",
		name,
	).Scan(&temp.Name, &temp.Pfp)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		fmt.Println("failed to retrieve data from database:", err)
		return nil, err
	}

	return &temp, nil
}
