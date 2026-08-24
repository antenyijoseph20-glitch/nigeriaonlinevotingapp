package services

import (
	"testing"
)

func TestZKPValidVoteVerification(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	service := NewCompleteLifecycleService(nil, key)

	// Enforce valid 64-character hex footprint token parameters
	mockToken := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	proof, err := service.GenerateZKPProof(1, mockToken, 1)
	if err != nil {
		t.Fatalf("Failed to generate cryptographic proof parameters: %v", err)
	}

	if !service.VerifyBallotProof(proof) {
		t.Error("Cryptographic Error: System failed to verify a mathematically valid ZKP ballot.")
	}
}

func TestZKPRejectsTamperedProof(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	service := NewCompleteLifecycleService(nil, key)
	mockToken := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	proof, _ := service.GenerateZKPProof(1, mockToken, 1)
	proof.ProofC = "A1B2C3D4E5F6"

	if service.VerifyBallotProof(proof) {
		t.Error("Security Rejection Failure: System accepted an altered or tampered cryptographic proof structure.")
	}
}
