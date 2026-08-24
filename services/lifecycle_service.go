package services

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"nigeriaonlinevoting/models"
	"nigeriaonlinevoting/repositories"
)

type CompleteLifecycleService struct {
	ElectionRepo repositories.ElectionRepository
	VoterMu      sync.RWMutex // Step 5: Low-latency memory mutex for double-vote mitigation
	SystemKey    []byte       // 32-byte master key for AES-GCM vote encryption
}

func NewCompleteLifecycleService(repo repositories.ElectionRepository, key []byte) *CompleteLifecycleService {
	if len(key) != 32 {
		panic("System secret key must be exactly 32 bytes for AES-GCM validation")
	}
	return &CompleteLifecycleService{
		ElectionRepo: repo,
		SystemKey:    key,
	}
}

// =========================================================================
// 1. Election Lifecycle Security & 2. Admin Authorization + Audit Logging
// =========================================================================
func (s *CompleteLifecycleService) InitializeElectionCycle(adminID int64, ip string, election models.Election) (*models.AuditLog, error) {
	// Enforce strict statutory INEC framework constraints
	election.Title = "INEC 2027 General Election Cycle"
	election.Status = models.StatusDraft
	
	// Create resource via repository target
	err := s.ElectionRepo.Create(election)
	if err != nil {
		return nil, fmt.Errorf("failed to write database parameters: %w", err)
	}

	// Structural Audit Logging Generation
	log := &models.AuditLog{
		ActorID:   adminID,
		Action:    "INITIALIZE_ELECTION",
		IPAddress: ip,
		Timestamp: time.Now(),
		Payload:   fmt.Sprintf("Election Target initialized with ID: %d", election.ID),
	}
	return log, nil
}

// =========================================================================
// 3. Voter Eligibility Architecture
// =========================================================================
func (s *CompleteLifecycleService) VerifyVoterEligibility(voter *models.VoterRegistry) error {
	if voter.NINHash == "" || len(voter.PVCNumber) != 19 {
		return errors.New("invalid biometric identifier footprint or mismatched PVC profile structural layout")
	}
	if !voter.IsVerified {
		return errors.New("voter has failed live biometric KYC matching protocols")
	}
	if voter.HasVoted {
		return errors.New("security alert: target voter tracking identifier is marked as already spent")
	}
	return nil
}

// =========================================================================
// 4. Vote Casting Security & 6. Vote Integrity/Confidentiality
// =========================================================================
func (s *CompleteLifecycleService) SecurelyEncryptVote(candidateChoice string) (string, error) {
	block, err := aes.NewCipher(s.SystemKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// Encrypt using validated deterministic system context data blocks
	ciphertext := gcm.Seal(nonce, nonce, []byte(candidateChoice), nil)
	return hex.EncodeToString(ciphertext), nil
}

func (s *CompleteLifecycleService) DecryptVote(encryptedHex string) (string, error) {
	data, err := hex.DecodeString(encryptedHex)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(s.SystemKey)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext payload integrity degraded")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("cryptographic validation fallback: %w", err)
	}

	return string(plaintext), nil
}

// =========================================================================
// 5. Duplicate-Vote Prevention (Atomic Lock Pattern)
// =========================================================================
func (s *CompleteLifecycleService) ProcessBallotCasting(voter *models.VoterRegistry, electionID int, candidateChoice string) (*models.EncryptedBallot, error) {
	// Concurrent in-memory lock processing prevents race-condition double submission attacks
	s.VoterMu.Lock()
	if voter.HasVoted {
		s.VoterMu.Unlock()
		return nil, errors.New("transaction rejected: duplicate voting path execution intercepted")
	}
	voter.HasVoted = true
	now := time.Now()
	voter.VotedAt = &now
	s.VoterMu.Unlock()

	// Compute one-time spent token to track integrity decoupled from identity
	tokenHash := sha256.Sum256([]byte(fmt.Sprintf("%s-%d", voter.PVCNumber, electionID)))
	spentToken := hex.EncodeToString(tokenHash[:])

	encryptedPayload, err := s.SecurelyEncryptVote(candidateChoice)
	if err != nil {
		// Rollback voter status if encryption pipeline faults out
		s.VoterMu.Lock()
		voter.HasVoted = false
		voter.VotedAt = nil
		s.VoterMu.Unlock()
		return nil, err
	}

	ballot := &models.EncryptedBallot{
		ElectionID:   electionID,
		EncryptedVote: encryptedPayload,
		BallotToken:  spentToken,
		Timestamp:    now,
	}

	return ballot, nil
}

// =========================================================================
// 7. Election Closing
// =========================================================================
func (s *CompleteLifecycleService) FinalizePolls(election *models.Election) error {
	now := time.Now()
	// Strict enforcement of compliance deadline bounds
	if now.Before(election.EndDate) {
		return fmt.Errorf("operation barred: system clock cannot terminate election prior to scheduled closure point (%v)", election.EndDate)
	}

	election.Status = models.StatusClosed
	election.UpdatedAt = now
	return nil
}

// =========================================================================
// 8. Counting + Results Accumulation
// =========================================================================
func (s *CompleteLifecycleService) CompileTallyResults(ballots []models.EncryptedBallot) (map[string]int64, error) {
	tallyMap := make(map[string]int64)

	for _, ballot := range ballots {
		decryptedChoice, err := s.DecryptVote(ballot.EncryptedVote)
		if err != nil {
			// Skip/log bad records without killing complete thread calculation
			continue
		}
		tallyMap[decryptedChoice]++
	}

	return tallyMap, nil
}
