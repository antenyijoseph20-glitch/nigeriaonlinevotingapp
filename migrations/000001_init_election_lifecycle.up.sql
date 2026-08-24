-- =========================================================================
-- DATABASE INITIALIZATION & COMPLIANCE SCHEMAS
-- SYSTEM TIMEZONE CONFIGURATION: WAT (West Africa Time / Africa/Lagos)
-- =========================================================================

BEGIN;

-- -------------------------------------------------------------------------
-- 1. AUDIT LOGS: Tracks all Admin and INEC Operator Interactions
-- -------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGSERIAL PRIMARY KEY,
    actor_id BIGINT NOT NULL,
    action VARCHAR(100) NOT NULL,
    ip_address VARCHAR(45) NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    payload TEXT NOT NULL
);

CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_timestamp ON audit_logs(timestamp);

-- -------------------------------------------------------------------------
-- 2. VOTER REGISTRY: Secure store for validation and double-voting blocks
-- -------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS voter_registries (
    voter_id BIGSERIAL PRIMARY KEY,
    nin_hash CHAR(64) NOT NULL UNIQUE,       -- SHA-256 string representation
    pvc_number CHAR(19) NOT NULL UNIQUE,     -- Statutory 19-character alpha-numeric card string
    state VARCHAR(50) NOT NULL,
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    has_voted BOOLEAN NOT NULL DEFAULT FALSE,
    voted_at TIMESTAMPTZ DEFAULT NULL,
    ballot_token CHAR(64) DEFAULT NULL UNIQUE
);

CREATE INDEX idx_voters_state ON voter_registries(state) WHERE is_verified = TRUE;

-- -------------------------------------------------------------------------
-- 3. ENCRYPTED BALLOTS: Completely decoupled from voters using spent tokens
-- -------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS encrypted_ballots (
    ballot_id BIGSERIAL PRIMARY KEY,
    election_id INT NOT NULL,
    encrypted_vote TEXT NOT NULL,            -- Hex encoded AES-GCM/Paillier block
    ballot_token CHAR(64) NOT NULL UNIQUE,   -- spent identifier matching voter token hash
    timestamp TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_ballots_election_id ON encrypted_ballots(election_id);

COMMIT;
