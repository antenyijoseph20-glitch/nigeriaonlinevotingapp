package services

import (
	"errors"
	"sync"
	"testing"
	"time"

	"nigeriaonlinevoting/models"
)

// Thread-safe in-memory mock repository implementation
type mockRepo struct {
	mu        sync.RWMutex
	elections map[int]models.Election
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		elections: make(map[int]models.Election),
	}
}

func (m *mockRepo) Create(e models.Election) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.elections[e.ID] = e
	return nil
}

func (m *mockRepo) GetByID(id int) (*models.Election, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	e, ok := m.elections[id]
	if !ok {
		return nil, errors.New("election not found")
	}
	return &e, nil
}

func (m *mockRepo) GetCurrent() (*models.Election, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, e := range m.elections {
		if e.Status == "open" {
			return &e, nil
		}
	}
	return nil, nil
}

func (m *mockRepo) GetAll() []models.Election {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []models.Election
	for _, e := range m.elections {
		list = append(list, e)
	}
	return list
}

func (m *mockRepo) Update(e models.Election) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.elections[e.ID] = e
	return nil
}

func (m *mockRepo) Delete(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.elections, id)
	return nil
}

func TestLifecycleDoubleVotingRaceCondition(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef") // Valid 32-byte production key
	repo := newMockRepo()
	service := NewCompleteLifecycleService(repo, key)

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
	repo := newMockRepo()
	service := NewCompleteLifecycleService(repo, key)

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

func TestElectionLifecycle_ChronologicalAndConcurrencyRules(t *testing.T) {
	repo := newMockRepo()
	service := NewElectionService(repo)
	now := time.Now()

	// 1. Rejects early opening
	_ = repo.Create(models.Election{
		ID:        1,
		Title:     "Early Test Election",
		Status:    "scheduled",
		StartDate: now.Add(1 * time.Hour),
		EndDate:   now.Add(5 * time.Hour),
	})
	if err := service.OpenElection(1); err == nil {
		t.Error("SECURITY FAILURE: Allowed opening election before StartDate")
	}

	// 2. Opens during active window
	_ = repo.Create(models.Election{
		ID:        2,
		Title:     "Active Test Election",
		Status:    "scheduled",
		StartDate: now.Add(-1 * time.Hour),
		EndDate:   now.Add(2 * time.Hour),
	})
	if err := service.OpenElection(2); err != nil {
		t.Errorf("EXPECTED SUCCESS: Failed to open election in valid window: %v", err)
	}

	// 3. Rejects opening expired election
	_ = repo.Create(models.Election{
		ID:        3,
		Title:     "Expired Test Election",
		Status:    "scheduled",
		StartDate: now.Add(-5 * time.Hour),
		EndDate:   now.Add(-1 * time.Hour),
	})
	if err := service.OpenElection(3); err == nil {
		t.Error("SECURITY FAILURE: Allowed opening expired election")
	}

	// 4. Rejects dual active elections
	_ = repo.Create(models.Election{
		ID:        4,
		Title:     "Conflicting Test Election",
		Status:    "scheduled",
		StartDate: now.Add(-1 * time.Hour),
		EndDate:   now.Add(2 * time.Hour),
	})
	if err := service.OpenElection(4); err == nil {
		t.Error("CONCURRENCY FAILURE: Allowed opening multiple active elections")
	}

	// 5. Rejects early administrative closure before EndDate
	if err := service.CloseElection(2); err == nil {
		t.Error("SECURITY FAILURE: Allowed administrative closure before EndDate")
	}
}