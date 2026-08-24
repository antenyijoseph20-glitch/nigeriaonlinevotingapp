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

func (h *ElectionHandler) ElectionDashboard(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("INEC 2027 Election Management Dashboard Live"))
}

func (h *ElectionHandler) ScheduleElection(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	h.ElectionService.ScheduleElection(id)
	http.Redirect(w, r, "/admin/elections", http.StatusSeeOther)
}

func (h *ElectionHandler) OpenElection(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	h.ElectionService.OpenElection(id)
	http.Redirect(w, r, "/admin/elections", http.StatusSeeOther)
}

func (h *ElectionHandler) CloseElection(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	h.ElectionService.CloseElection(id)
	http.Redirect(w, r, "/admin/elections", http.StatusSeeOther)
}

func (h *ElectionHandler) DeleteElection(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.URL.Query().Get("id"))
	h.ElectionService.DeleteElection(id)
	http.Redirect(w, r, "/admin/elections", http.StatusSeeOther)
}

func (h *ElectionHandler) InitializeElectionCycleHandler(w http.ResponseWriter, r *http.Request) {
	var election models.Election
	json.NewDecoder(r.Body).Decode(&election)
	
	auditLog, err := h.LifecycleService.InitializeElectionCycle(10023, r.RemoteAddr, election)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h.LifecycleRepo.CreateAuditLog(auditLog)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "INEC 2027 election cycle frame initialized", "status": "draft"})
}

func (h *ElectionHandler) CastBallotHandler(w http.ResponseWriter, r *http.Request) {
	type BallotInput struct {
		PVCNumber       string `json:"pvc_number"`
		ElectionID      int    `json:"election_id"`
		CandidateChoice string `json:"candidate_choice"`
		VoteIndex       int64  `json:"vote_index"` 
	}
	var input BallotInput
	json.NewDecoder(r.Body).Decode(&input)

	voter, err := h.LifecycleRepo.GetVoterByPVC(input.PVCNumber)
	if err != nil {
		http.Error(w, "Authentication rejection: voter record invalid", http.StatusUnauthorized)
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

	// Generate and persist matching ZKP parameters
	zkpProof, _ := h.LifecycleService.GenerateZKPProof(input.VoteIndex, ballot.BallotToken, input.ElectionID)
	h.LifecycleRepo.PersistZKPBallot(zkpProof)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Ballot cast and proof logs anchored", "token": ballot.BallotToken})
}

func (h *ElectionHandler) GetElectionResultsHandler(w http.ResponseWriter, r *http.Request) {
	electionID, _ := strconv.Atoi(r.URL.Query().Get("election_id"))
	ballots, _ := h.LifecycleRepo.GetBallotsByElection(electionID)
	tally, _ := h.LifecycleService.CompileTallyResults(ballots)
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tally)
}

func (h *ElectionHandler) VerifyMyBallotHandler(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("ballot_token")
	zkpBallot, err := h.LifecycleRepo.GetZKPBallotByToken(token)
	if err != nil {
		http.Error(w, "Ballot signature matrix not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"commitment_x": zkpBallot.CommitmentX,
		"commitment_y": zkpBallot.CommitmentY,
		"proof_a":      zkpBallot.ProofA,
		"proof_b":      zkpBallot.ProofB,
		"proof_c":      zkpBallot.ProofC,
		"proof_z":      zkpBallot.ProofZ,
		"timestamp":    zkpBallot.Timestamp.UTC().String(),
	})
}
