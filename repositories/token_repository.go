package repositories

import (
	"encoding/json"
	"errors"
	"os"
	"sync"

	"nigeriaonlinevoting/models"
)

type TokenRepository interface {
	CreateToken(token models.VoterToken) error
	VerifyAndUseToken(tokenStr string, electionID int) (bool, error)
}

type JSONTokenRepository struct {
	filePath string
	mutex    sync.RWMutex
}

func NewJSONTokenRepository(filePath string) *JSONTokenRepository {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		_ = os.WriteFile(filePath, []byte("[]"), 0644)
	}
	return &JSONTokenRepository{filePath: filePath}
}

func (r *JSONTokenRepository) loadTokens() ([]models.VoterToken, error) {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return nil, err
	}
	var tokens []models.VoterToken
	err = json.Unmarshal(data, &tokens)
	return tokens, err
}

func (r *JSONTokenRepository) saveTokens(tokens []models.VoterToken) error {
	data, err := json.MarshalIndent(tokens, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(r.filePath, data, 0644)
}

func (r *JSONTokenRepository) CreateToken(token models.VoterToken) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	tokens, err := r.loadTokens()
	if err != nil {
		return err
	}

	tokens = append(tokens, token)
	return r.saveTokens(tokens)
}

func (r *JSONTokenRepository) VerifyAndUseToken(tokenStr string, electionID int) (bool, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	tokens, err := r.loadTokens()
	if err != nil {
		return false, err
	}

	for i, t := range tokens {
		if t.Token == tokenStr && t.ElectionID == electionID {
			if t.IsUsed {
				return false, errors.New("token has already been spent")
			}
			tokens[i].IsUsed = true
			err = r.saveTokens(tokens)
			if err != nil {
				return false, err
			}
			return true, nil
		}
	}

	return false, errors.New("invalid or fraudulent token signature")
}
