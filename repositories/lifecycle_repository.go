package repositories

import (
	"database/sql"
	"errors"
	"fmt"

	"nigeriaonlinevoting/models"
)

type PostgresLifecycleRepository struct {
	DB *sql.DB
}

func NewPostgresLifecycleRepository(db *sql.DB) *PostgresLifecycleRepository {
	if db == nil {
		panic("database connection instance cannot be nil")
	}
	return &PostgresLifecycleRepository{DB: db}
}

func (r *PostgresLifecycleRepository) CreateAuditLog(log *models.AuditLog) error {
	query := `
		INSERT INTO audit_logs (actor_id, action, ip_address, timestamp, payload)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id;
	`
	return r.DB.QueryRow(query, log.ActorID, log.Action, log.IPAddress, log.Timestamp, log.Payload).Scan(&log.ID)
}

func (r *PostgresLifecycleRepository) GetVoterByPVC(pvcNumber string) (*models.VoterRegistry, error) {
	query := `
		SELECT voter_id, nin_hash, pvc_number, state, is_verified, has_voted, voted_at, ballot_token
		FROM voter_registries WHERE pvc_number = $1;
	`
	v := &models.VoterRegistry{}
	var votedAt sql.NullTime
	var ballotToken sql.NullString

	err := r.DB.QueryRow(query, pvcNumber).Scan(
		&v.VoterID, &v.NINHash, &v.PVCNumber, &v.State, &v.IsVerified, &v.HasVoted, &votedAt, &ballotToken,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("voter record with the given PVC number not found: %w", err)
		}
		return nil, err
	}

	if votedAt.Valid { v.VotedAt = &votedAt.Time }
	if ballotToken.Valid { v.BallotToken = ballotToken.String }
	return v, nil
}

func (r *PostgresLifecycleRepository) PersistCastBallot(voter *models.VoterRegistry, ballot *models.EncryptedBallot) error {
	tx, err := r.DB.Begin()
	if err != nil { return err }
	defer tx.Rollback()

	queryVoter := `UPDATE voter_registries SET has_voted = TRUE, voted_at = $1, ballot_token = $2 WHERE voter_id = $3 AND has_voted = FALSE;`
	res, err := tx.Exec(queryVoter, voter.VotedAt, ballot.BallotToken, voter.VoterID)
	if err != nil { return err }

	rows, _ := res.RowsAffected()
	if rows == 0 { return errors.New("double voting attempt isolated at database boundary") }

	queryBallot := `INSERT INTO encrypted_ballots (election_id, encrypted_vote, ballot_token, timestamp) VALUES ($1, $2, $3, $4) RETURNING ballot_id;`
	err = tx.QueryRow(queryBallot, ballot.ElectionID, ballot.EncryptedVote, ballot.BallotToken, ballot.Timestamp).Scan(&ballot.BallotID)
	if err != nil { return err }

	return tx.Commit()
}

func (r *PostgresLifecycleRepository) PersistZKPBallot(b *models.ZKPBallot) error {
	query := `
		INSERT INTO cryptographic_zkp_ballots (election_id, ballot_token, commitment_x, commitment_y, proof_a, proof_b, proof_c, proof_z)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING ballot_id;
	`
	return r.DB.QueryRow(query, b.ElectionID, b.BallotToken, b.CommitmentX, b.CommitmentY, b.ProofA, b.ProofB, b.ProofC, b.ProofZ).Scan(&b.BallotID)
}

func (r *PostgresLifecycleRepository) GetZKPBallotByToken(token string) (*models.ZKPBallot, error) {
	query := `SELECT ballot_id, election_id, ballot_token, commitment_x, commitment_y, proof_a, proof_b, proof_c, proof_z, timestamp FROM cryptographic_zkp_ballots WHERE ballot_token = $1;`
	b := &models.ZKPBallot{}
	err := r.DB.QueryRow(query, token).Scan(&b.BallotID, &b.ElectionID, &b.BallotToken, &b.CommitmentX, &b.CommitmentY, &b.ProofA, &b.ProofB, &b.ProofC, &b.ProofZ, &b.Timestamp)
	return b, err
}

func (r *PostgresLifecycleRepository) GetBallotsByElection(electionID int) ([]models.EncryptedBallot, error) {
	query := `SELECT ballot_id, election_id, encrypted_vote, ballot_token, timestamp FROM encrypted_ballots WHERE election_id = $1;`
	rows, err := r.DB.Query(query, electionID)
	if err != nil { return nil, err }
	defer rows.Close()

	var ballots []models.EncryptedBallot
	for rows.Next() {
		var b models.EncryptedBallot
		if err := rows.Scan(&b.BallotID, &b.ElectionID, &b.EncryptedVote, &b.BallotToken, &b.Timestamp); err != nil { return nil, err }
		ballots = append(ballots, b)
	}
	return ballots, nil
}
