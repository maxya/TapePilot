-- Canonicalize existing volume UTC timestamps to 9-digit nanosecond precision
-- so SQLite BINARY keyset pagination matches chronological ordering.
UPDATE volumes SET created_at=tapepilot_utc_instant_v1(created_at);
