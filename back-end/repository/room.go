package repository

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"sync"
)

// ChatClient represents a single WebSocket connection to /api/v1/chat.
// Multiple browser tabs for the same user each get their own ChatClient.
type ChatClient struct {
	User *User
	Send chan []byte
	Room *Room
}

// MemberClient represents a single WebSocket connection to /api/v1/chat/members.
type MemberClient struct {
	User *User
	Send chan []byte
	Room *Room
}

type Room struct {
	Id int64

	// Channels consumed exclusively by run()
	JoinChat       chan *ChatClient
	LeaveChat      chan *ChatClient
	JoinMembers    chan *MemberClient
	LeaveMembers   chan *MemberClient
	NewMessage     chan []byte

	// Protected by mu for read access outside run() (e.g. UsersToJSON).
	mu             sync.RWMutex
	chatClients    map[*ChatClient]bool
	memberClients  map[*MemberClient]bool
}

func CreateRoom() *Room {
	roomId := rand.Int64N(math.MaxInt64-1) + 1

	var room *Room = &Room{
		Id:            roomId,
		JoinChat:      make(chan *ChatClient),
		LeaveChat:     make(chan *ChatClient),
		JoinMembers:   make(chan *MemberClient),
		LeaveMembers:  make(chan *MemberClient),
		NewMessage:    make(chan []byte),
		chatClients:   make(map[*ChatClient]bool),
		memberClients: make(map[*MemberClient]bool),
	}
	go room.run()
	return room
}

func (r *Room) run() {
	fmt.Println(r.Id, " has started running")

	for {
		select {
		case client := <-r.JoinChat:
			r.mu.Lock()
			r.chatClients[client] = true
			r.mu.Unlock()
			r.broadcastMembers()

		case client := <-r.LeaveChat:
			r.mu.Lock()
			if _, ok := r.chatClients[client]; ok {
				delete(r.chatClients, client)
				close(client.Send)
			}
			r.mu.Unlock()
			r.broadcastMembers()

		case client := <-r.JoinMembers:
			r.mu.Lock()
			r.memberClients[client] = true
			r.mu.Unlock()
			// Send the current member list immediately to the new member client.
			snapshot := r.UsersToJSON()
			select {
			case client.Send <- snapshot:
			default:
			}

		case client := <-r.LeaveMembers:
			r.mu.Lock()
			if _, ok := r.memberClients[client]; ok {
				delete(r.memberClients, client)
				close(client.Send)
			}
			r.mu.Unlock()

		case msg := <-r.NewMessage:
			r.mu.RLock()
			for client := range r.chatClients {
				select {
				case client.Send <- msg:
				default:
					// Client too slow; drop the message to avoid blocking.
				}
			}
			r.mu.RUnlock()
		}
	}
}

// broadcastMembers sends the current UsersToJSON snapshot to all member clients.
func (r *Room) broadcastMembers() {
	snapshot := r.UsersToJSON()
	r.mu.RLock()
	for mc := range r.memberClients {
		select {
		case mc.Send <- snapshot:
		default:
		}
	}
	r.mu.RUnlock()
}

type memberInfo struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Pfp  string `json:"pfp"`
}

type jsonResponse struct {
	Members []memberInfo `json:"members"`
}

func (r *Room) UsersToJSON() []byte {
	r.mu.RLock()
	// Deduplicate by user ID so multiple tabs for the same user show once.
	seen := make(map[int64]bool)
	members := make([]memberInfo, 0, len(r.chatClients))
	for client := range r.chatClients {
		if client.User == nil {
			continue
		}
		if !seen[client.User.Id] {
			seen[client.User.Id] = true
			members = append(members, memberInfo{
				ID:   client.User.Id,
				Name: client.User.Name,
				Pfp:  client.User.Pfp,
			})
		}
	}
	r.mu.RUnlock()

	sort.Slice(members, func(i, j int) bool {
		if members[i].Name != members[j].Name {
			return members[i].Name < members[j].Name
		}
		return members[i].ID < members[j].ID
	})

	answer, err := json.Marshal(jsonResponse{Members: members})
	if err != nil {
		fmt.Println("UsersToJSON marshal failed:", err)
		return []byte(`{"members":[]}`)
	}
	return answer
}
