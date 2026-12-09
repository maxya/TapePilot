-- Keyset scans for long-lived installations keep history pages bounded.
CREATE INDEX jobs_history ON jobs(created_at,id);
CREATE INDEX jobs_state_history ON jobs(state,created_at,id);
CREATE INDEX volumes_inventory ON volumes(created_at,id);
