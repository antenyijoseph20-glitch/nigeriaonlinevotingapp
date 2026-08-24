package models

import "time"

type CastBallot struct {
	ID          int       `json:"id"`
	ElectionID  int       `json:"election_id"`
	CandidateID int       `json:"candidate_id"`
	Timestamp   time.Time `json:"timestamp"`
}
