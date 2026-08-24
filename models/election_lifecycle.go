package models

import (
	"crypto/sha256"
	"encoding/hex"
	"math/big"
	"time"
)

const (
	StatusDraft     = "draft"
	StatusScheduled = "scheduled"
	StatusOpen      = "open"
	StatusClosed    = "closed"
	StatusAudited   = "audited"
)

type AuditLog struct {
	ID        int64     `json:"id"`
	ActorID   int64     `json:"actor_id"`
	Action    string    `json:"action"` 
	IPAddress string    `json:"ip_address"`
	Timestamp time.Time `json:"timestamp"`
	Payload   string    `json:"payload"`
}

type VoterRegistry struct {
	VoterID     int64      `json:"voter_id"`
	NINHash     string     `json:"nin_hash"`       
	PVCNumber   string     `json:"pvc_number"`     
	State       string     `json:"state"`          
	IsVerified  bool       `json:"is_verified"`    
	HasVoted    bool       `json:"has_voted"`      
	VotedAt     *time.Time `json:"voted_at,omitempty"`
	BallotToken string     `json:"ballot_token,omitempty"` 
}

type EncryptedBallot struct {
	BallotID        int64     `json:"ballot_id"`
	ElectionID      int       `json:"election_id"`
	EncryptedVote   string    `json:"encrypted_vote"`  
	VerificationTag string    `json:"verification_tag"`
	BallotToken     string    `json:"ballot_token"`    
	Timestamp       time.Time `json:"timestamp"`
}

type ZKPBallot struct {
	BallotID    int64     `json:"ballot_id"`
	ElectionID  int       `json:"election_id"`
	BallotToken string    `json:"ballot_token"` 
	Timestamp   time.Time `json:"timestamp"`
	CommitmentX string    `json:"commitment_x"`
	CommitmentY string    `json:"commitment_y"`
	ProofA      string    `json:"proof_a"`
	ProofB      string    `json:"proof_b"`
	ProofC      string    `json:"proof_c"` 
	ProofZ      string    `json:"proof_z"` 
}

type ElectionResult struct {
	CandidateName string  `json:"candidate_name"`
	VoteCount     int64   `json:"vote_count"`
	Percentage    float64 `json:"percentage"`
}

func CalculateNINHash(nin string) string {
	hash := sha256.Sum256([]byte(nin))
	return hex.EncodeToString(hash[:])
}

func GenerateZKPChallenge(gX, gY, a, b *big.Int) *big.Int {
	h := sha256.New()
	h.Write(gX.Bytes())
	h.Write(gY.Bytes())
	h.Write(a.Bytes())
	h.Write(b.Bytes())
	return new(big.Int).SetBytes(h.Sum(nil))
}
