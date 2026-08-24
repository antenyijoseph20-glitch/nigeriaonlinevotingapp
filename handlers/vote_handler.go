package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"nigeriaonlinevoting/services"
)

type VoteHandler struct {
	TokenService *services.TokenService
}

func NewVoteHandler(tokenSvc *services.TokenService) *VoteHandler {
	return &VoteHandler{TokenService: tokenSvc}
}

// RequestToken creates an anonymous token, then returns it.
func (h *VoteHandler) RequestToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get active user ID from session context layer
	userIDStr := r.FormValue("user_id")
	electionIDStr := r.FormValue("election_id")

	userID, _ := strconv.Atoi(userIDStr)
	electionID, _ := strconv.Atoi(electionIDStr)

	token, err := h.TokenService.GenerateVoterToken(userID, electionID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"voter_token": token,
		"message":     "Anonymous token successfully generated. Store this token locally to sign your ballot.",
	})
}
