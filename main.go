package main

import (
	"database/sql"
	"fmt"
	"net/http"

	_ "github.com/lib/pq"
	"nigeriaonlinevoting/handlers"
	"nigeriaonlinevoting/middleware"
	"nigeriaonlinevoting/repositories"
	"nigeriaonlinevoting/services"
)

func main() {
	userRepo := repositories.NewJSONRepository("data/users.json")
	verificationRepo := repositories.NewVerificationRepository("data/verifications.json")
	electionRepo := repositories.NewElectionRepository("data/elections.json")
	partyRepo := repositories.NewPartyRepository("data/parties.json")
	positionRepo := repositories.NewPositionRepository("data/positions.json")
	candidateRepo := repositories.NewCandidateRepository("data/candidates.json")
	tokenRepo := repositories.NewJSONTokenRepository("data/tokens.json")
	ballotRepo := repositories.NewJSONBallotRepository("data/ballots.json")

	dbConnStr := "postgres://postgres:secretpassword@localhost:5432/nigeriaonlinevoting?sslmode=disable"
	dbInstance, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize database connection parameters: %v", err))
	}
	defer dbInstance.Close()

	lifecycleRepo := repositories.NewPostgresLifecycleRepository(dbInstance)

	authService := services.NewAuthService(userRepo)
	verificationService := services.NewVerificationService(verificationRepo, userRepo)
	electionService := services.NewElectionService(electionRepo)
	partyService := services.NewPartyService(partyRepo)
	positionService := services.NewPositionService(positionRepo)
	candidateService := services.NewCandidateService(candidateRepo, electionRepo, partyRepo, positionRepo)
	adminService := services.NewAdminService(userRepo, verificationRepo)
	tokenService := services.NewTokenService(tokenRepo, userRepo, electionRepo)

	cryptographicSecretKey := []byte("0123456789abcdef0123456789abcdef")
	lifecycleService := services.NewCompleteLifecycleService(electionRepo, cryptographicSecretKey)

	authHandler := handlers.NewAuthHandler(authService)
	dashboardHandler := handlers.NewDashboardHandler(authService, verificationService)
	profileHandler := handlers.NewProfileHandler(authService)
	verificationHandler := handlers.NewVerificationHandler(verificationService)
	adminHandler := handlers.NewAdminHandler(adminService)
	adminVerificationHandler := handlers.NewAdminVerificationHandler(verificationService)
	adminApproveHandler := handlers.NewAdminApproveHandler(verificationService)
	adminRejectHandler := handlers.NewAdminRejectHandler(verificationService)
	electionHandler := handlers.NewElectionHandler(electionService, lifecycleService, lifecycleRepo)
	partyHandler := handlers.NewPartyHandler(partyService)
	positionHandler := handlers.NewPositionHandler(positionService)
	candidateHandler := handlers.NewCandidateHandler(candidateService, electionService, partyService, positionService)
	voteHandler := handlers.NewVoteHandler(tokenService)
	ballotHandler := handlers.NewBallotHandler(tokenService, ballotRepo)
	boothHandler := handlers.NewBoothHandler(electionService, candidateRepo)

	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/register", authHandler.Register)
	http.HandleFunc("/login", authHandler.Login)
	http.HandleFunc("/logout", handlers.Logout)

	http.HandleFunc("/dashboard", middleware.RequireAuth(dashboardHandler.Dashboard))
	http.HandleFunc("/profile", middleware.RequireAuth(profileHandler.Profile))
	http.HandleFunc("/verification", middleware.RequireAuth(verificationHandler.Verification))
	http.HandleFunc("/vote/request-token", middleware.RequireAuth(voteHandler.RequestToken))
	http.HandleFunc("/vote/cast-ballot", middleware.RequireAuth(ballotHandler.CastBallot))
	http.HandleFunc("/vote/booth", middleware.RequireAuth(boothHandler.VotingBooth))

	http.HandleFunc("/admin", middleware.RequireAuth(middleware.RequireAdmin(adminHandler.Dashboard)))
	http.HandleFunc("/admin/verification", middleware.RequireAuth(middleware.RequireAdmin(adminVerificationHandler.View)))
	http.HandleFunc("/admin/approve", middleware.RequireAuth(middleware.RequireAdmin(adminApproveHandler.Approve)))
	http.HandleFunc("/admin/reject", middleware.RequireAuth(middleware.RequireAdmin(adminRejectHandler.Reject)))

	http.HandleFunc("/admin/elections", middleware.RequireAuth(middleware.RequireAdmin(electionHandler.ElectionDashboard)))
	http.HandleFunc("/admin/election/schedule", middleware.RequireAuth(middleware.RequireAdmin(electionHandler.ScheduleElection)))
	http.HandleFunc("/admin/election/open", middleware.RequireAuth(middleware.RequireAdmin(electionHandler.OpenElection)))
	http.HandleFunc("/admin/election/close", middleware.RequireAuth(middleware.RequireAdmin(electionHandler.CloseElection)))
	http.HandleFunc("/admin/election/delete", middleware.RequireAuth(middleware.RequireAdmin(electionHandler.DeleteElection)))

	http.HandleFunc("/api/v1/election/initialize", middleware.RequireAuth(middleware.RequireAdmin(electionHandler.InitializeElectionCycleHandler)))
	http.HandleFunc("/api/v1/election/cast", middleware.RequireAuth(electionHandler.CastBallotHandler))
	http.HandleFunc("/api/v1/election/results", electionHandler.GetElectionResultsHandler)

	http.HandleFunc("/admin/parties", middleware.RequireAuth(middleware.RequireAdmin(partyHandler.PartyDashboard)))
	http.HandleFunc("/admin/party/activate", middleware.RequireAuth(middleware.RequireAdmin(partyHandler.Activate)))
	http.HandleFunc("/admin/party/deactivate", middleware.RequireAuth(middleware.RequireAdmin(partyHandler.Deactivate)))
	http.HandleFunc("/admin/party/delete", middleware.RequireAuth(middleware.RequireAdmin(partyHandler.Delete)))

	http.HandleFunc("/admin/positions", middleware.RequireAuth(middleware.RequireAdmin(positionHandler.PositionDashboard)))
	http.HandleFunc("/admin/position/activate", middleware.RequireAuth(middleware.RequireAdmin(positionHandler.Activate)))
	http.HandleFunc("/admin/position/deactivate", middleware.RequireAuth(middleware.RequireAdmin(positionHandler.Deactivate)))
	http.HandleFunc("/admin/position/delete", middleware.RequireAuth(middleware.RequireAdmin(positionHandler.Delete)))

	http.HandleFunc("/admin/candidates", middleware.RequireAuth(middleware.RequireAdmin(candidateHandler.CandidateDashboard)))
	http.HandleFunc("/admin/candidate/approve", middleware.RequireAuth(middleware.RequireAdmin(candidateHandler.Approve)))
	http.HandleFunc("/admin/candidate/activate", middleware.RequireAuth(middleware.RequireAdmin(candidateHandler.Activate)))
	http.HandleFunc("/admin/candidate/deactivate", middleware.RequireAuth(middleware.RequireAdmin(candidateHandler.Deactivate)))
	http.HandleFunc("/admin/candidate/delete", middleware.RequireAuth(middleware.RequireAdmin(candidateHandler.Delete)))

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	port := ":8080"
	fmt.Printf("Nigeria Online Voting Engine Live on port %s\n", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		panic(fmt.Sprintf("Failed to initialize structural network server: %v", err))
	}
}
