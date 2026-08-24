package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"nigeriaonlinevoting/models"
	"nigeriaonlinevoting/repositories"
	"nigeriaonlinevoting/services"
)

type ElectionHandler struct {
	ElectionService  *services.ElectionService
	LifecycleService *services.CompleteLifecycleService
	LifecycleRepo    *repositories.PostgresLifecycleRepository
}

func NewElectionHandler(
	service *services.ElectionService,
	lifecycleService *services.CompleteLifecycleService,
	lifecycleRepo *repositories.PostgresLifecycleRepository,
) *ElectionHandler {
	return &ElectionHandler{
		ElectionService:  service,
		LifecycleService: lifecycleService,
		LifecycleRepo:    lifecycleRepo,
	}
}

// =========================================================================
// UI Render Endpoints (Used by HTML Frontend Actions)
// =========================================================================

func (h *ElectionHandler) ElectionDashboard(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("INEC 2027 Election Management Dashboard Live"))
}

func (h *ElectionHandler) ScheduleElection(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	if err := h.ElectionService.ScheduleElection(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (h *ElectionHandler) OpenElection(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	if err := h.ElectionService.OpenElection(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (h *ElectionHandler) CloseElection(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	if err := h.ElectionService.CloseElection(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func (h *ElectionHandler) DeleteElection(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	if err := h.ElectionService.DeleteElection(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

// =========================================================================
// Cryptographic Secure JSON API Endpoints
// =========================================================================

func (h *ElectionHandler) InitializeElectionCycleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	var election models.Election
	if err := json.NewDecoder(r.Body).Decode(&election); err != nil {
		http.Error(w, "Malformed request payload metadata", http.StatusBadRequest)
		return
	}
	var simulatedAdminID int64 = 10023
	clientIP := r.RemoteAddr

	auditLog, err := h.LifecycleService.InitializeElectionCycle(simulatedAdminID, clientIP, election)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := h.LifecycleRepo.CreateAuditLog(auditLog); err != nil {
		http.Error(w, "Failed to commit security audit log parameters", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "INEC 2027 statutory election target initialized successfully",
		"status":  models.StatusDraft,
	})
}

func (h *ElectionHandler) CastBallotHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	type BallotInput struct {
		PVCNumber       string `json:"pvc_number"`
		ElectionID      int    `json:"election_id"`
		CandidateChoice string `json:"candidate_choice"`
	}
	var input BallotInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid ballot execution format parameters", http.StatusBadRequest)
		return
	}
	voter, err := h.LifecycleRepo.GetVoterByPVC(input.PVCNumber)
	if err != nil {
		http.Error(w, "Authentication rejection: voter record credentials invalid", http.StatusUnauthorized)
		return
	}
	if err := h.LifecycleService.VerifyVoterEligibility(voter); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	ballot, err := h.LifecycleService.ProcessBallotCasting(voter, input.ElectionID, input.CandidateChoice)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err := h.LifecycleRepo.PersistCastBallot(voter, ballot); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Democratic ballot cast securely and anonymized successfully",
		"token":   ballot.BallotToken,
	})
}

func (h *ElectionHandler) GetElectionResultsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	electionID, err := strconv.Atoi(r.URL.Query().Get("election_id"))
	if err != nil || electionID <= 0 {
		http.Error(w, "Invalid or missing election parameter reference identifier", http.StatusBadRequest)
		return
	}
	ballots, err := h.LifecycleRepo.GetBallotsByElection(electionID)
	if err != nil {
		http.Error(w, "Failed to capture cryptographic record sets", http.StatusInternalServerError)
		return
	}
	tally, err := h.LifecycleService.CompileTallyResults(ballots)
	if err != nil {
		http.Error(w, "Failed to parse decrypted election tallies", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(tally)
}
