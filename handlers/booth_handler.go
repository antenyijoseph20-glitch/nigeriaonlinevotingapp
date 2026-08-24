package handlers

import (
	"html/template"
	"net/http"

	"nigeriaonlinevoting/repositories"
	"nigeriaonlinevoting/services"
)

type BoothHandler struct {
	ElectionService *services.ElectionService
	CandidateRepo   repositories.CandidateRepository
}

func NewBoothHandler(
	electionSvc *services.ElectionService,
	candRepo repositories.CandidateRepository,
) *BoothHandler {
	return &BoothHandler{
		ElectionService: electionSvc,
		CandidateRepo:   candRepo,
	}
}

type BoothPageData struct {
	Election   interface{} // Matches your models.Election structure
	Candidates interface{} // Array slice of models.Candidate
	User       interface{} // The active voter session instance
}

// VotingBooth serves the secure interactive live balloting interface
func (h *BoothHandler) VotingBooth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Fetch the active open election across the federation
	activeElection, err := h.ElectionService.GetCurrentElection()
	if err != nil {
		http.Error(w, "Unable to query current election metrics", http.StatusInternalServerError)
		return
	}

	var candidates interface{}
	if activeElection != nil {
		// 2. Fetch all candidates standing for elections
		// If your repo has an explicit FilterByElection method, map it here.
		// Otherwise, pass all candidates for the user to make a choice.
		candidates = h.CandidateRepo.GetAll()
	}

	// Mocking user profile context from active session layer
	// Modify this mapping block to fetch your actual authenticated user instance
	currentUser := map[string]interface{}{
		"ID": 1, // Placeholder: populate dynamically from context middleware sessions
	}

	data := BoothPageData{
		Election:   activeElection,
		Candidates: candidates,
		User:       currentUser,
	}

	tmpl, err := template.ParseFiles("templates/voting.html")
	if err != nil {
		http.Error(w, "Critical error: Unable to load secure voting booth components.", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Critical error: Unable to render secure voting booth template layer.", http.StatusInternalServerError)
		return
	}
}
