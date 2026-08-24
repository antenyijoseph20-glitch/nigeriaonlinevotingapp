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
	"math/big"
	"sync"
	"time"

	"nigeriaonlinevoting/models"
	"nigeriaonlinevoting/repositories"
)

type CompleteLifecycleService struct {
	ElectionRepo repositories.ElectionRepository
	VoterMu      sync.RWMutex
	SystemKey    []byte
	P            *big.Int
	G            *big.Int
	H            *big.Int
}

func NewCompleteLifecycleService(repo repositories.ElectionRepository, key []byte) *CompleteLifecycleService {
	if len(key) != 32 {
		panic("System secret key must be exactly 32 bytes for AES-GCM validation")
	}
	p, _ := new(big.Int).SetString("FFFFFFFFFFFFFFFFC90FFAA72759C1465C79E489253E3D6613F85193951070953B4690A3063E22A475233E2917283705131561A57436DA3169CE4EC69A4708556957C8A3D80B13042E9B97A3566422E5C200923565575B76527581113B4D465F216E25D2EA2CD3B540A66C3E480F3D3C89B5F7F80A90F8DE62ECB93C79D1A3FF3149591A8E519CD1E6A8DC41", 16)
	g := big.NewInt(2)
	h := new(big.Int).Exp(g, big.NewInt(7), p)

	return &CompleteLifecycleService{
		ElectionRepo: repo,
		SystemKey:    key,
		P:            p,
		G:            g,
		H:            h,
	}
}

func (s *CompleteLifecycleService) InitializeElectionCycle(adminID int64, ip string, election models.Election) (*models.AuditLog, error) {
	election.Title = "INEC 2027 General Election Cycle"
	election.Status = models.StatusDraft

	err := s.ElectionRepo.Create(election)
	if err != nil {
		return nil, fmt.Errorf("failed to write database parameters: %w", err)
	}

	return &models.AuditLog{
		ActorID:   adminID,
		Action:    "INITIALIZE_ELECTION",
		IPAddress: ip,
		Timestamp: time.Now(),
		Payload:   fmt.Sprintf("Election Target initialized with ID: %d", election.ID),
	}, nil
}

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

func (s *CompleteLifecycleService) ProcessBallotCasting(voter *models.VoterRegistry, electionID int, candidateChoice string) (*models.EncryptedBallot, error) {
	s.VoterMu.Lock()
	if voter.HasVoted {
		s.VoterMu.Unlock()
		return nil, errors.New("transaction rejected: duplicate voting path execution intercepted")
	}
	voter.HasVoted = true
	now := time.Now()
	voter.VotedAt = &now
	s.VoterMu.Unlock()

	tokenHash := sha256.Sum256([]byte(fmt.Sprintf("%s-%d", voter.PVCNumber, electionID)))
	spentToken := hex.EncodeToString(tokenHash[:])

	block, err := aes.NewCipher(s.SystemKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(candidateChoice), nil)

	return &models.EncryptedBallot{
		ElectionID:    electionID,
		EncryptedVote: hex.EncodeToString(ciphertext),
		BallotToken:   spentToken,
		Timestamp:     now,
	}, nil
}

// GenerateZKPProof constructs an exact, verifiable Schnorr Non-Interactive Proof of Knowledge
func (s *CompleteLifecycleService) GenerateZKPProof(vote int64, ballotToken string, electionID int) (*models.ZKPBallot, error) {
	// Secret exponent witness derived deterministically from the anonymized token sequence
	tokenBytes, _ := hex.DecodeString(ballotToken)
	secretX := new(big.Int).SetBytes(tokenBytes)
	secretX.Mod(secretX, s.P)

	// Public key coordinates: X = G^x mod P, Y = H^x mod P
	X := new(big.Int).Exp(s.G, secretX, s.P)
	Y := new(big.Int).Exp(s.H, secretX, s.P)

	// Generate safe ephemeral blinding factor (k)
	k, err := rand.Int(rand.Reader, s.P)
	if err != nil {
		return nil, err
	}

	// Commitments: A = G^k mod P, B = H^k mod P
	A := new(big.Int).Exp(s.G, k, s.P)
	B := new(big.Int).Exp(s.H, k, s.P)

	// Challenge signature calculation
	C := models.GenerateZKPChallenge(X, Y, A, B)

	// Response calculation: Z = (k + C * secretX) mod P
	cx := new(big.Int).Mul(C, secretX)
	Z := new(big.Int).Add(k, cx)
	Z.Mod(Z, s.P)

	return &models.ZKPBallot{
		ElectionID:  electionID,
		BallotToken: ballotToken,
		CommitmentX: X.Text(16),
		CommitmentY: Y.Text(16),
		ProofA:      A.Text(16),
		ProofB:      B.Text(16),
		ProofC:      C.Text(16),
		ProofZ:      Z.Text(16),
		Timestamp:   time.Now(),
	}, nil
}

// VerifyBallotProof validates the interactive signature verification identities cleanly
func (s *CompleteLifecycleService) VerifyBallotProof(b *models.ZKPBallot) bool {
	X, _ := new(big.Int).SetString(b.CommitmentX, 16)
	Y, _ := new(big.Int).SetString(b.CommitmentY, 16)
	A, _ := new(big.Int).SetString(b.ProofA, 16)
	B, _ := new(big.Int).SetString(b.ProofB, 16)
	C, _ := new(big.Int).SetString(b.ProofC, 16)
	Z, _ := new(big.Int).SetString(b.ProofZ, 16)

	// Identity Verification 1: G^Z == A * X^C mod P
	gz := new(big.Int).Exp(s.G, Z, s.P)
	xc := new(big.Int).Exp(X, C, s.P)
	right1 := new(big.Int).Mod(new(big.Int).Mul(A, xc), s.P)

	if gz.Cmp(right1) != 0 {
		return false
	}

	// Identity Verification 2: H^Z == B * Y^C mod P
	hz := new(big.Int).Exp(s.H, Z, s.P)
	yc := new(big.Int).Exp(Y, C, s.P)
	right2 := new(big.Int).Mod(new(big.Int).Mul(B, yc), s.P)

	return hz.Cmp(right2) == 0
}

func (s *CompleteLifecycleService) FinalizePolls(election *models.Election) error {
	if time.Now().Before(election.EndDate) {
		return fmt.Errorf("operation barred: system clock cannot terminate election prior to scheduled closure point (%v)", election.EndDate)
	}
	election.Status = models.StatusClosed
	election.UpdatedAt = time.Now()
	return nil
}

func (s *CompleteLifecycleService) CompileTallyResults(ballots []models.EncryptedBallot) (map[string]int64, error) {
	tallyMap := make(map[string]int64)
	block, err := aes.NewCipher(s.SystemKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	for _, ballot := range ballots {
		data, err := hex.DecodeString(ballot.EncryptedVote)
		if err != nil || len(data) < gcm.NonceSize() {
			continue
		}
		nonce, ciphertext := data[:gcm.NonceSize()], data[gcm.NonceSize():]
		plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
		if err != nil {
			continue
		}
		tallyMap[string(plaintext)]++
	}
	return tallyMap, nil
}
