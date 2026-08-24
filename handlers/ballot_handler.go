package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"nigeriaonlinevoting/repositories"
	"nigeriaonlinevoting/services"
)

type BallotHandler struct {
	TokenService *services.TokenService
	BallotRepo   repositories.BallotRepository
}

func NewBallotHandler(tokenSvc *services.TokenService, ballotRepo repositories.BallotRepository) *BallotHandler {
	return &BallotHandler{
		TokenService: tokenSvc,
		BallotRepo:   ballotRepo,
	}
}

func (h *BallotHandler) CastBallot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	tokenStr := r.FormValue("voter_token")
	electionIDStr := r.FormValue("election_id")
	candidateIDStr := r.FormValue("candidate_id")

	electionID, _ := strconv.Atoi(electionIDStr)
	candidateID, _ := strconv.Atoi(candidateIDStr)

	if tokenStr == "" || electionID <= 0 || candidateID <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Missing mandatory ballot parameter elements"})
		return
	}

	// 1. Validate and Burn Token (Ensures single-use anonymity)
	isValid, err := h.TokenService.TokenRepo.VerifyAndUseToken(tokenStr, electionID)
	if err != nil || !isValid {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid, fraudulent, or expired voter token signature"})
		return
	}

	// 2. Commit the vote to our independent ballot box ledger
	err = h.BallotRepo.SaveBallot(electionID, candidateID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to safely record ballot allocation"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Ballot cast successfully and anonymously. Verification token has been permanently burned.",
	})
}
