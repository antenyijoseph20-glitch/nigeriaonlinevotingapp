package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"nigeriaonlinevoting/models"
	"nigeriaonlinevoting/repositories"
)

type TokenService struct {
	TokenRepo    repositories.TokenRepository
	UserRepo     *repositories.JSONRepository // Explicitly bound to match the pointer struct instance
	ElectionRepo repositories.ElectionRepository
}

func NewTokenService(
	tokenRepo repositories.TokenRepository,
	userRepo *repositories.JSONRepository, // Expecting pointer input matching repository constructor factory
	electionRepo repositories.ElectionRepository,
) *TokenService {
	return &TokenService{
		TokenRepo:    tokenRepo,
		UserRepo:     userRepo,
		ElectionRepo: electionRepo,
	}
}

// GenerateVoterToken authenticates eligibility, updates voter status, and spits out an anonymous token.
func (s *TokenService) GenerateVoterToken(userID int, electionID int) (string, error) {
	// 1. Verify election is actively open
	election, err := s.ElectionRepo.GetByID(electionID)
	if err != nil || election == nil || election.Status != "open" {
		return "", errors.New("voting is currently closed for this election tier")
	}

	// 2. Fetch voter and verify eligibility securely
	user, err := s.UserRepo.GetByID(userID) 
	if err != nil || user == nil {
		return "", errors.New("voter record identification failed")
	}

	if !user.IsVerified {
		return "", errors.New("access denied: biometric profile authentication pending")
	}

	if user.HasVoted {
		return "", errors.New("security block: duplicate ballot submission detected for this profile")
	}

	// 3. Flag user profile as voted BEFORE generating token (Prevents race conditions)
	user.HasVoted = true
	err = s.UserRepo.Update(*user)
	if err != nil {
		return "", errors.New("failed to securely update voter status")
	}

	// 4. Generate cryptographically secure token completely decoupled from user metadata
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", errors.New("cryptographic token allocation error")
	}
	tokenString := hex.EncodeToString(bytes)

	voterToken := models.VoterToken{
		Token:      tokenString,
		ElectionID: electionID,
		IsUsed:     false,
		CreatedAt:  time.Now(),
	}

	err = s.TokenRepo.CreateToken(voterToken)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
