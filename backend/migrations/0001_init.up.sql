-- 0001_init.up.sql
-- Initial schema for Fyphost. See docs/DATABASE.md for rationale.

BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS citext;

-- ----------------------------------------------------------------------
-- users
-- ----------------------------------------------------------------------
CREATE TABLE users (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email          CITEXT NOT NULL UNIQUE,
    email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    display_name   TEXT,
    avatar_url     TEXT,
    password_hash  TEXT,
    quota_bytes    BIGINT NOT NULL DEFAULT 0,    -- 0 = unlimited
    used_bytes     BIGINT NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (used_bytes >= 0),
    CHECK (quota_bytes >= 0)
);
CREATE INDEX users_created_at_idx ON users (created_at DESC);

-- ----------------------------------------------------------------------
-- otp_codes  (audit trail; Redis is source of truth for verification)
-- ----------------------------------------------------------------------
CREATE TABLE otp_codes (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email       CITEXT NOT NULL,
    purpose     TEXT NOT NULL CHECK (purpose IN ('login','signup','email_change')),
    code_hash   TEXT NOT NULL,
    attempts    INT NOT NULL DEFAULT 0,
    consumed_at TIMESTAMPTZ,
    expires_at  TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    ip          INET,
    user_agent  TEXT
);
CREATE INDEX otp_codes_email_created_idx ON otp_codes (email, created_at DESC);
CREATE INDEX otp_codes_expires_idx ON otp_codes (expires_at);

-- ----------------------------------------------------------------------
-- refresh_tokens
-- ----------------------------------------------------------------------
CREATE TABLE refresh_tokens (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash  BYTEA NOT NULL UNIQUE,           -- sha256
    family_id   UUID NOT NULL,
    expires_at  TIMESTAMPTZ NOT NULL,
    revoked_at  TIMESTAMPTZ,
    ip          INET,
    user_agent  TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX refresh_tokens_user_idx   ON refresh_tokens (user_id);
CREATE INDEX refresh_tokens_family_idx ON refresh_tokens (family_id);

-- ----------------------------------------------------------------------
-- media
-- ----------------------------------------------------------------------
CREATE TABLE media (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source          TEXT NOT NULL DEFAULT 'terabox',
    source_url      TEXT NOT NULL,
    source_url_hash BYTEA NOT NULL UNIQUE,       -- sha256 of source_url
    name            TEXT NOT NULL,
    size_bytes      BIGINT NOT NULL DEFAULT 0,
    thumbnail_url   TEXT,
    mime            TEXT,
    default_quality TEXT,
    extracted_at    TIMESTAMPTZ,
    extractor_meta  JSONB,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX media_extracted_at_idx ON media (extracted_at DESC NULLS LAST);

-- ----------------------------------------------------------------------
-- media_variants
-- ----------------------------------------------------------------------
CREATE TABLE media_variants (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    media_id     UUID NOT NULL REFERENCES media(id) ON DELETE CASCADE,
    quality      TEXT NOT NULL,                  -- '360p', '480p', '720p', ...
    kind         TEXT NOT NULL CHECK (kind IN ('hls','mp4')),
    upstream_url TEXT NOT NULL,
    bytes        BIGINT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (media_id, quality, kind)
);

-- ----------------------------------------------------------------------
-- saved_media
-- ----------------------------------------------------------------------
CREATE TABLE saved_media (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    media_id       UUID NOT NULL REFERENCES media(id) ON DELETE RESTRICT,
    variant_id     UUID NOT NULL REFERENCES media_variants(id) ON DELETE RESTRICT,
    state          TEXT NOT NULL DEFAULT 'pending'
                       CHECK (state IN ('pending','downloading','ready','failed')),
    storage_path   TEXT,
    bytes          BIGINT,
    sha256         BYTEA,
    error_message  TEXT,
    progress_pct   SMALLINT NOT NULL DEFAULT 0 CHECK (progress_pct BETWEEN 0 AND 100),
    enqueued_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    started_at     TIMESTAMPTZ,
    completed_at   TIMESTAMPTZ,
    last_played_at TIMESTAMPTZ,
    UNIQUE (user_id, media_id, variant_id)
);
CREATE INDEX saved_media_user_completed_idx
    ON saved_media (user_id, completed_at DESC NULLS LAST);
CREATE INDEX saved_media_state_idx
    ON saved_media (state);

-- ----------------------------------------------------------------------
-- thumbnails
-- ----------------------------------------------------------------------
CREATE TABLE thumbnails (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    media_id     UUID NOT NULL UNIQUE REFERENCES media(id) ON DELETE CASCADE,
    storage_path TEXT NOT NULL,
    width        INT,
    height       INT,
    bytes        INT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ----------------------------------------------------------------------
-- cache_entries  (hot HLS segment cache; LRU eviction)
-- ----------------------------------------------------------------------
CREATE TABLE cache_entries (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cache_key    TEXT NOT NULL UNIQUE,           -- sha1(upstream_url)
    storage_path TEXT NOT NULL,
    bytes        BIGINT NOT NULL,
    last_hit_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    hit_count    BIGINT NOT NULL DEFAULT 0,
    expires_at   TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX cache_entries_lru_idx    ON cache_entries (last_hit_at);
CREATE INDEX cache_entries_expiry_idx ON cache_entries (expires_at);

-- ----------------------------------------------------------------------
-- stream_sessions  (audit + revocation; tokens themselves live in Redis)
-- ----------------------------------------------------------------------
CREATE TABLE stream_sessions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID REFERENCES users(id) ON DELETE SET NULL,
    media_id    UUID NOT NULL REFERENCES media(id) ON DELETE CASCADE,
    variant_id  UUID NOT NULL REFERENCES media_variants(id) ON DELETE CASCADE,
    token_hash  BYTEA NOT NULL UNIQUE,
    purpose     TEXT NOT NULL CHECK (purpose IN ('stream','download_proxy')),
    expires_at  TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    revoked_at  TIMESTAMPTZ
);
CREATE INDEX stream_sessions_expires_idx ON stream_sessions (expires_at);

-- ----------------------------------------------------------------------
-- share_links
-- ----------------------------------------------------------------------
CREATE TABLE share_links (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    saved_id      UUID NOT NULL REFERENCES saved_media(id) ON DELETE CASCADE,
    slug          TEXT NOT NULL UNIQUE,
    password_hash TEXT,
    expires_at    TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    revoked_at    TIMESTAMPTZ
);

-- ----------------------------------------------------------------------
-- playback_history  (Continue-watching support)
-- ----------------------------------------------------------------------
CREATE TABLE playback_history (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    saved_id     UUID NOT NULL REFERENCES saved_media(id) ON DELETE CASCADE,
    position_sec INT NOT NULL DEFAULT 0,
    duration_sec INT NOT NULL DEFAULT 0,
    played_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, saved_id)
);
CREATE INDEX playback_history_user_idx
    ON playback_history (user_id, played_at DESC);

-- ----------------------------------------------------------------------
-- queue_jobs  (mirror of important Asynq tasks for human inspection)
-- ----------------------------------------------------------------------
CREATE TABLE queue_jobs (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    task_type    TEXT NOT NULL,
    payload      JSONB,
    state        TEXT NOT NULL CHECK (state IN ('running','done','failed')),
    error        TEXT,
    attempts     INT NOT NULL DEFAULT 0,
    started_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    finished_at  TIMESTAMPTZ
);
CREATE INDEX queue_jobs_task_state_idx ON queue_jobs (task_type, state);

-- ----------------------------------------------------------------------
-- updated_at maintenance trigger (only on tables with updated_at)
-- ----------------------------------------------------------------------
CREATE OR REPLACE FUNCTION fyphost_set_updated_at() RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_set_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION fyphost_set_updated_at();

CREATE TRIGGER media_set_updated_at
    BEFORE UPDATE ON media
    FOR EACH ROW EXECUTE FUNCTION fyphost_set_updated_at();

COMMIT;
