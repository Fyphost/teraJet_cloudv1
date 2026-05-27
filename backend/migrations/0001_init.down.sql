-- 0001_init.down.sql

BEGIN;

DROP TRIGGER IF EXISTS media_set_updated_at ON media;
DROP TRIGGER IF EXISTS users_set_updated_at ON users;
DROP FUNCTION IF EXISTS fyphost_set_updated_at();

DROP TABLE IF EXISTS queue_jobs;
DROP TABLE IF EXISTS playback_history;
DROP TABLE IF EXISTS share_links;
DROP TABLE IF EXISTS stream_sessions;
DROP TABLE IF EXISTS cache_entries;
DROP TABLE IF EXISTS thumbnails;
DROP TABLE IF EXISTS saved_media;
DROP TABLE IF EXISTS media_variants;
DROP TABLE IF EXISTS media;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS otp_codes;
DROP TABLE IF EXISTS users;

-- Extensions are not dropped; they may be in use by other databases.

COMMIT;
