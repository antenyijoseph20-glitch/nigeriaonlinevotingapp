BEGIN;

CREATE TABLE IF NOT EXISTS cryptographic_zkp_ballots (
    ballot_id BIGSERIAL PRIMARY KEY,
    election_id INT NOT NULL,
    ballot_token CHAR(64) NOT NULL UNIQUE,
    commitment_x TEXT NOT NULL,
    commitment_y TEXT NOT NULL,
    proof_a TEXT NOT NULL,
    proof_b TEXT NOT NULL,
    proof_c TEXT NOT NULL,
    proof_z TEXT NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_zkp_election ON cryptographic_zkp_ballots(election_id);

COMMIT;
