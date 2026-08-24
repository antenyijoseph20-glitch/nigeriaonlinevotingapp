package repositories

import (
	"encoding/json"
	"os"
	"sync"
	"time"

	"nigeriaonlinevoting/models"
)

type BallotRepository interface {
	SaveBallot(electionID, candidateID int) error
}

type JSONBallotRepository struct {
	filePath string
	mutex    sync.RWMutex
}

func NewJSONBallotRepository(filePath string) *JSONBallotRepository {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		_ = os.WriteFile(filePath, []byte("[]"), 0644)
	}
	return &JSONBallotRepository{filePath: filePath}
}

func (r *JSONBallotRepository) loadBallots() ([]models.CastBallot, error) {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return nil, err
	}
	var ballots []models.CastBallot
	err = json.Unmarshal(data, &ballots)
	return ballots, err
}

func (r *JSONBallotRepository) saveBallots(ballots []models.CastBallot) error {
	data, err := json.MarshalIndent(ballots, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

func (r *JSONBallotRepository) SaveBallot(electionID, candidateID int) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	ballots, err := r.loadBallots()
	if err != nil {
		return err
	}

	newBallot := models.CastBallot{
		ID:          len(ballots) + 1,
		ElectionID:  electionID,
		CandidateID: candidateID,
		Timestamp:   time.Now(),
	}

	ballots = append(ballots, newBallot)
	return r.saveBallots(ballots)
}
