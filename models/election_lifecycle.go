package models

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// Election States
const (
	StatusDraft     = "draft"
	StatusScheduled = "scheduled"
	StatusOpen      = "open"
	StatusClosed    = "closed"
	StatusAudited   = "audited"
)

// AuditLog captures every critical administrative mutation
type AuditLog struct {
	ID        int64     `json:"id"`
	ActorID   int64     `json:"actor_id"`
	Action    string    `json:"action"` // e.g., "INITIALIZE_ELECTION", "OPEN_POLLS"
	IPAddress string    `json:"ip_address"`
	Timestamp time.Time `json:"timestamp"`
	Payload   string    `json:"payload"`
}

// Voter Registry entries with cryptographic compliance fields
type VoterRegistry struct {
	VoterID     int64      `json:"voter_id"`
	NINHash     string     `json:"nin_hash"`    // Hex representation of SHA-256(NIN)
	PVCNumber   string     `json:"pvc_number"`  // Permanent Voter Card alphanumeric identifier
	State       string     `json:"state"`       // State of registration
	IsVerified  bool       `json:"is_verified"` // Biometric/KYC verification milestone
	HasVoted    bool       `json:"has_voted"`   // Instantaneous double-voting protection switch
	VotedAt     *time.Time `json:"voted_at,omitempty"`
	BallotToken string     `json:"ballot_token,omitempty"` // Cryptographic blind signature token
}

// EncryptedBallot decouples the voter identity from the choice entirely
type EncryptedBallot struct {
	BallotID        int64     `json:"ballot_id"`
	ElectionID      int       `json:"election_id"`
	EncryptedVote   string    `json:"encrypted_vote"`   // Paillier or AES-GCM cipher payload
	VerificationTag string    `json:"verification_tag"` // Zero-Knowledge Proof validation metadata
	BallotToken     string    `json:"ballot_token"`     // Spent one-time blind signature token
	Timestamp       time.Time `json:"timestamp"`
}

// ElectionResult holds tally aggregates per candidate
type ElectionResult struct {
	CandidateName string  `json:"candidate_name"`
	VoteCount     int64   `json:"vote_count"`
	Percentage    float64 `json:"percentage"`
}

// CalculateNINHash ensures uniform hashing across the engine scope
func CalculateNINHash(nin string) string {
	hash := sha256.Sum256([]byte(nin))
	return hex.EncodeToString(hash[:])
}
