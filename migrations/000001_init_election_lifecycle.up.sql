BEGIN;

CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGSERIAL PRIMARY KEY,
    actor_id BIGINT NOT NULL,
    action VARCHAR(100) NOT NULL,
    ip_address VARCHAR(45) NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    payload TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS voter_registries (
    voter_id BIGSERIAL PRIMARY KEY,
    nin_hash CHAR(64) NOT NULL UNIQUE,       
    pvc_number CHAR(19) NOT NULL UNIQUE,     
    state VARCHAR(50) NOT NULL,
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    has_voted BOOLEAN NOT NULL DEFAULT FALSE,
    voted_at TIMESTAMPTZ DEFAULT NULL,
    ballot_token CHAR(64) DEFAULT NULL UNIQUE
);

CREATE INDEX idx_voters_state ON voter_registries(state) WHERE is_verified = TRUE;

CREATE TABLE IF NOT EXISTS encrypted_ballots (
    ballot_id BIGSERIAL PRIMARY KEY,
    election_id INT NOT NULL,
    encrypted_vote TEXT NOT NULL,            
    ballot_token CHAR(64) NOT NULL UNIQUE,   
    timestamp TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_ballots_election_id ON encrypted_ballots(election_id);

COMMIT;
