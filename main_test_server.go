package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"nigeriaonlinevoting/models"
)

// In-Memory Database Simulation
type MockDatabase struct {
	mu        sync.RWMutex
	voters    map[string]*models.VoterRegistry
	ballots   map[int][]models.EncryptedBallot
	auditLogs []models.AuditLog
}

var db = &MockDatabase{
	voters: map[string]*models.VoterRegistry{
		"1234567890123456789": {
			VoterID:    9901,
			NINHash:    "mock_nin_hash_footprint_xyz",
			PVCNumber:  "1234567890123456789",
			State:      "FCT",
			IsVerified: true,
			HasVoted:   false,
		},
	},
	ballots:   make(map[int][]models.EncryptedBallot),
	auditLogs: make([]models.AuditLog, 0),
}

func main() {
	// 1. Initialize Election Endpoint Mock Route
	http.HandleFunc("/test/api/v1/election/initialize", func(w http.ResponseWriter, r *http.Request) {
		var el models.Election
		json.NewDecoder(r.Body).Decode(&el)
		
		db.mu.Lock()
		db.auditLogs = append(db.auditLogs, models.AuditLog{
			ID:        int64(len(db.auditLogs) + 1),
			ActorID:   10023,
			Action:    "INITIALIZE_ELECTION",
			IPAddress: r.RemoteAddr,
			Timestamp: time.Now(),
			Payload:   "INEC 2027 statutory election target initialized successfully",
		})
		db.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "INEC 2027 statutory election target initialized successfully",
			"status":  "draft",
		})
	})

	// 2. Cast Ballot Endpoint Mock Route with Strict Double-Voting Mutex Check
	http.HandleFunc("/test/api/v1/election/cast", func(w http.ResponseWriter, r *http.Request) {
		type Input struct {
			PVCNumber       string `json:"pvc_number"`
			ElectionID      int    `json:"election_id"`
			CandidateChoice string `json:"candidate_choice"`
		}
		var in Input
		json.NewDecoder(r.Body).Decode(&in)

		db.mu.Lock()
		voter, exists := db.voters[in.PVCNumber]
		if !exists {
			db.mu.Unlock()
			http.Error(w, "Voter credentials invalid", http.StatusUnauthorized)
			return
		}
		if voter.HasVoted {
			db.mu.Unlock()
			http.Error(w, "transaction rejected: duplicate voting path execution intercepted", http.StatusConflict)
			return
		}

		// Commit voting lock state immediately
		voter.HasVoted = true
		now := time.Now()
		voter.VotedAt = &now
		voter.BallotToken = "token_hash_" + strconv.Itoa(int(voter.VoterID))

		ballot := models.EncryptedBallot{
			BallotID:      int64(len(db.ballots[in.ElectionID]) + 1),
			ElectionID:    in.ElectionID,
			EncryptedVote: in.CandidateChoice, // plaintext for mock visibility
			BallotToken:   voter.BallotToken,
			Timestamp:     now,
		}
		db.ballots[in.ElectionID] = append(db.ballots[in.ElectionID], ballot)
		db.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Democratic ballot cast securely and anonymized successfully",
			"token":   ballot.BallotToken,
		})
	})

	// 3. Tally Compiler Mock Route
	http.HandleFunc("/test/api/v1/election/results", func(w http.ResponseWriter, r *http.Request) {
		elID, _ := strconv.Atoi(r.URL.Query().Get("election_id"))
		
		db.mu.RLock()
		ballots := db.ballots[elID]
		tally := make(map[string]int64)
		for _, b := range ballots {
			tally[b.EncryptedVote]++
		}
		db.mu.RUnlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(tally)
	})

	port := ":8888"
	fmt.Printf("[+] Diagnostic Bypass Testing Server Live on port %s\n", port)
	http.ListenAndServe(port, nil)
}
