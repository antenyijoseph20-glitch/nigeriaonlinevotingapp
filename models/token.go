package models

import "time"

type VoterToken struct {
	Token     string    `json:"token"`
	ElectionID int       `json:"election_id"`
	IsUsed    bool      `json:"is_used"`
	CreatedAt time.Time `json:"created_at"`
}
