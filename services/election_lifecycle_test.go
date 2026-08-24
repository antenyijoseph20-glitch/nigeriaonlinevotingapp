package services

import (
	"sync"
	"testing"
	"time"

	"nigeriaonlinevoting/models"
)

// Mock repository implementation to satisfy interface architecture binding paths
type mockRepo struct{}

func (m *mockRepo) Create(e models.Election) error           { return nil }
func (m *mockRepo) GetByID(id int) (*models.Election, error) { return &models.Election{}, nil }
func (m *mockRepo) GetCurrent() (*models.Election, error)     { return &models.Election{}, nil }
func (m *mockRepo) GetAll() []models.Election                { return []models.Election{} }
func (m *mockRepo) Update(e models.Election) error           { return nil }
func (m *mockRepo) Delete(id int) error                     { return nil }

func TestLifecycleDoubleVotingRaceCondition(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef") // Valid 32-byte production key
	service := NewCompleteLifecycleService(&mockRepo{}, key)

	voter := &models.VoterRegistry{
		VoterID:    202711,
		PVCNumber:  "90F5B12345678901234",
		IsVerified: true,
		HasVoted:   false,
	}

	var wg sync.WaitGroup
	workers := 50
	errChan := make(chan error, workers)

	// Simulate high-density concurrency assault (50 simultaneous duplicate vote requests)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := service.ProcessBallotCasting(voter, 1, "CANDIDATE_A")
			if err != nil {
				errChan <- err
			}
		}()
	}

	wg.Wait()
	close(errChan)

	successfulVotes := workers - len(errChan)
	if successfulVotes != 1 {
		t.Errorf("CRITICAL SECURITY LEAK: Detected %d successful ballot submissions for a single voter credential payload!", successfulVotes)
	} else {
		t.Logf("[SUCCESS] Concurrency Guard verified. Blocked %d parallel voting attempts.", len(errChan))
	}
}

func TestPrematureElectionClosureProtection(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	service := NewCompleteLifecycleService(&mockRepo{}, key)

	futureElection := &models.Election{
		ID:        7,
		StartDate: time.Now().Add(-1 * time.Hour),
		EndDate:   time.Now().Add(5 * time.Hour), // Scheduled to close in 5 hours
		Status:    "open",
	}

	err := service.FinalizePolls(futureElection)
	if err == nil {
		t.Error("COMPLIANCE LEAK: System allowed early administrative termination before scheduled statutory INEC closure time.")
	} else {
		t.Logf("[SUCCESS] Early termination intercepted successfully: %v", err)
	}
}