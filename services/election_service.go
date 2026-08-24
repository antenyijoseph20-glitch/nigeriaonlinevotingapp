package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"nigeriaonlinevoting/models"
	"nigeriaonlinevoting/repositories"
)

type ElectionService struct {
	ElectionRepo repositories.ElectionRepository
}

// =====================================
// Constructor
// =====================================

func NewElectionService(
	repo repositories.ElectionRepository,
) *ElectionService {

	return &ElectionService{
		ElectionRepo: repo,
	}
}

// =====================================
// Create Election (INEC Compliant)
// =====================================

func (s *ElectionService) CreateElection(
	election models.Election,
) error {

	if s.ElectionRepo == nil {
		return errors.New("election repository is required")
	}

	election.Title = strings.TrimSpace(
		election.Title,
	)

	election.Description = strings.TrimSpace(
		election.Description,
	)

	if election.Title == "" {
		return errors.New(
			"election title is required",
		)
	}

	// -------------------------------------
	// Enforce Immutable Authentic INEC Dates
	// -------------------------------------
	titleLower := strings.ToLower(election.Title)

	if strings.Contains(titleLower, "presidential") || strings.Contains(titleLower, "national assembly") {
		// INEC Official Date: 16 January 2027. Time: 08:30 AM to 02:30 PM WAT
		election.StartDate = time.Date(2027, time.January, 16, 8, 30, 0, 0, time.Local)
		election.EndDate = time.Date(2027, time.January, 16, 14, 30, 0, 0, time.Local)
	} else if strings.Contains(titleLower, "governorship") || strings.Contains(titleLower, "state") {
		// INEC Official Date: 06 February 2027. Time: 08:30 AM to 02:30 PM WAT
		election.StartDate = time.Date(2027, time.February, 6, 8, 30, 0, 0, time.Local)
		election.EndDate = time.Date(2027, time.February, 6, 14, 30, 0, 0, time.Local)
	} else {
		// Strict fallback enforcement for auxiliary/off-cycle elections
		if election.StartDate.IsZero() {
			return errors.New("election start date is required")
		}
		if election.EndDate.IsZero() {
			return errors.New("election end date is required")
		}
		if !election.EndDate.After(election.StartDate) {
			return errors.New("end date must be after start date")
		}
	}

	// -------------------------------------
	// Set Initial Status Lifecycle
	// -------------------------------------
	election.Status = "draft"

	now := time.Now()
	election.CreatedAt = now
	election.UpdatedAt = now

	return s.ElectionRepo.Create(
		election,
	)
}

// =====================================
// Get Election By ID
// =====================================

func (s *ElectionService) GetElectionByID(
	id int,
) (*models.Election, error) {

	if s.ElectionRepo == nil {
		return nil, errors.New(
			"election repository is required",
		)
	}

	if id <= 0 {
		return nil, errors.New(
			"invalid election ID",
		)
	}

	return s.ElectionRepo.GetByID(
		id,
	)
}

// =====================================
// Get Current Election
// =====================================

func (s *ElectionService) GetCurrentElection() (
	*models.Election,
	error,
) {

	if s.ElectionRepo == nil {
		return nil, errors.New(
			"election repository is required",
		)
	}

	return s.ElectionRepo.GetCurrent()
}

// =====================================
// Get All Elections
// =====================================

func (s *ElectionService) GetAllElections() []models.Election {

	if s.ElectionRepo == nil {
		return []models.Election{}
	}

	return s.ElectionRepo.GetAll()
}

// =====================================
// Update Election
// =====================================

func (s *ElectionService) UpdateElection(
	election models.Election,
) error {

	if s.ElectionRepo == nil {
		return errors.New(
			"election repository is required",
		)
	}

	if election.ID <= 0 {
		return errors.New(
			"invalid election ID",
		)
	}

	election.Title = strings.TrimSpace(
		election.Title,
	)

	election.Description = strings.TrimSpace(
		election.Description,
	)

	if election.Title == "" {
		return errors.New(
			"election title is required",
		)
	}

	// Re-verify temporal compliance upon modifications
	titleLower := strings.ToLower(election.Title)
	if strings.Contains(titleLower, "presidential") || strings.Contains(titleLower, "national assembly") {
		election.StartDate = time.Date(2027, time.January, 16, 8, 30, 0, 0, time.Local)
		election.EndDate = time.Date(2027, time.January, 16, 14, 30, 0, 0, time.Local)
	} else if strings.Contains(titleLower, "governorship") || strings.Contains(titleLower, "state") {
		election.StartDate = time.Date(2027, time.February, 6, 8, 30, 0, 0, time.Local)
		election.EndDate = time.Date(2027, time.February, 6, 14, 30, 0, 0, time.Local)
	}

	existing, err := s.ElectionRepo.GetByID(
		election.ID,
	)
	if err != nil {
		return err
	}

	if existing.Status == "open" && election.Status != "open" {
		return errors.New(
			"cannot change the status of an active open election",
		)
	}

	election.CreatedAt = existing.CreatedAt
	election.UpdatedAt = time.Now()

	return s.ElectionRepo.Update(
		election,
	)
}

// =====================================
// Delete Election
// =====================================

func (s *ElectionService) DeleteElection(
	id int,
) error {

	if s.ElectionRepo == nil {
		return errors.New(
			"election repository is required",
		)
	}

	if id <= 0 {
		return errors.New(
			"invalid election ID",
		)
	}

	election, err := s.ElectionRepo.GetByID(
		id,
	)
	if err != nil {
		return err
	}

	if election.Status == "open" {
		return errors.New(
			"security policy violation: cannot delete an ongoing active election",
		)
	}

	return s.ElectionRepo.Delete(
		id,
	)
}

// =====================================
// Schedule Election
// =====================================

func (s *ElectionService) ScheduleElection(
	id int,
) error {

	if s.ElectionRepo == nil {
		return errors.New(
			"election repository is required",
		)
	}

	if id <= 0 {
		return errors.New(
			"invalid election ID",
		)
	}

	election, err := s.ElectionRepo.GetByID(
		id,
	)
	if err != nil {
		return err
	}

	if election.Status != "draft" {
		return errors.New(
			"only a draft election can be scheduled",
		)
	}

	election.Status = "scheduled"
	election.UpdatedAt = time.Now()

	return s.ElectionRepo.Update(*election)
}

// =====================================
// Open Election (Chronological Locking)
// =====================================

func (s *ElectionService) OpenElection(id int) error {

	if s.ElectionRepo == nil {
		return errors.New(
			"election repository is required",
		)
	}

	if id <= 0 {
		return errors.New(
			"invalid election ID",
		)
	}

	election, err := s.ElectionRepo.GetByID(
		id,
	)
	if err != nil {
		return err
	}

	if election.Status != "scheduled" {
		return errors.New(
			"only a scheduled election can be formally opened",
		)
	}

	now := time.Now()

	// Anti-Fraud Verification: Enforce actual date arrival matching INEC
	if now.Before(election.StartDate) {
		return fmt.Errorf("credible enforcement failure: current time is before official voting window commencement (%s)",
			election.StartDate.Format("02 Jan 2006 15:04 MST"))
	}

	if now.After(election.EndDate) {
		return errors.New("credible enforcement failure: official voting time window for this cycle has expired")
	}

	current, err := s.ElectionRepo.GetCurrent()
	if err != nil {
		return err
	}

	if current != nil && current.ID != election.ID {
		return errors.New(
			"concurrency protection block: another polling line is currently open across the federation",
		)
	}

	election.Status = "open"
	election.UpdatedAt = now

	return s.ElectionRepo.Update(
		*election,
	)
}

// =====================================
// Close Election
// =====================================

func (s *ElectionService) CloseElection(id int) error {

	if s.ElectionRepo == nil {
		return errors.New(
			"election repository is required",
		)
	}

	if id <= 0 {
		return errors.New(
			"invalid election ID",
		)
	}

	election, err := s.ElectionRepo.GetByID(
		id,
	)
	if err != nil {
		return err
	}

	if election.Status == "closed" {
		return errors.New(
			"election is already closed",
		)
	}

	if election.Status != "open" {
		return errors.New(
			"only an actively open election can be closed",
		)
	}

	election.Status = "closed"
	election.UpdatedAt = time.Now()

	return s.ElectionRepo.Update(
		*election,
	)
}
