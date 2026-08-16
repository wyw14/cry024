CREATE INDEX IF NOT EXISTS idx_serviceApplications_serviceDesk_status ON serviceApplications(serviceDesk_id,status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_serviceApplications_creator ON serviceApplications(creator_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_serviceApplications_tags ON serviceApplications USING gin(tags);
CREATE INDEX IF NOT EXISTS idx_comments_serviceApplication_time ON comments(serviceApplication_id,created_at);
CREATE INDEX IF NOT EXISTS idx_audit_serviceDesk_time ON audit_events(serviceDesk_id,created_at DESC);
CREATE INDEX IF NOT EXISTS idx_refresh_family ON refresh_tokens(family_id) WHERE revoked_at IS NULL;
