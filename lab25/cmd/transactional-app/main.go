package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Simulated DB structure
type DB struct {
	Users  []User   `json:"users"`
	Outbox []Outbox `json:"outbox"`
}

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

type Outbox struct {
	ID        string    `json:"id"`
	EventType string    `json:"type"`
	Payload   string    `json:"payload"`
	CreatedAt time.Time `json:"created_at"`
	Sent      bool      `json:"sent"`
}

func main() {
	// 1. Load "Database" (JSON file)
	// In a real app, this would be `BEGIN TRANSACTION`
	db := loadDB()

	// 2. Perform Business Logic (Create User)
	newUser := User{ID: "u-101", Email: "alice@example.com"}
	db.Users = append(db.Users, newUser)
	fmt.Printf("[TX] Created User: %s\n", newUser.Email)

	// 3. Write to Outbox (Same Transaction)
	event := Outbox{
		ID:        fmt.Sprintf("evt-%d", time.Now().UnixNano()),
		EventType: "user.created",
		Payload:   `{"id":"u-101"}`,
		CreatedAt: time.Now(),
		Sent:      false,
	}
	db.Outbox = append(db.Outbox, event)
	fmt.Printf("[TX] Appended to Outbox: %s\n", event.ID)

	// 4. Commit Transaction
	saveDB(db)
	fmt.Println("[TX] Committed.")
}

func loadDB() DB {
	data, err := os.ReadFile("db.json")
	if os.IsNotExist(err) {
		return DB{Users: []User{}, Outbox: []Outbox{}}
	}
	var db DB
	json.Unmarshal(data, &db)
	return db
}

func saveDB(db DB) {
	data, _ := json.MarshalIndent(db, "", "  ")
	os.WriteFile("db.json", data, 0644)
}
