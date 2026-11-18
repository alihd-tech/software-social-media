CREATE TABLE api_rate_windows (
 bucket bytea NOT NULL,
 window_start timestamptz NOT NULL,
 hits integer NOT NULL CHECK(hits>0),
 PRIMARY KEY(bucket,window_start)
);
CREATE INDEX api_rate_expiry ON api_rate_windows(window_start);
ALTER TABLE sessions ADD COLUMN created_at timestamptz NOT NULL DEFAULT now();
CREATE INDEX sessions_account ON sessions(account_id,expires_at);
CREATE TABLE platform_moderators (
 account_id uuid PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
 granted_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE social_reports ADD COLUMN resolved_at timestamptz;
ALTER TABLE software_review_reports ADD COLUMN resolved_at timestamptz;
ALTER TABLE software_reviews ADD COLUMN moderated_at timestamptz;
CREATE OR REPLACE VIEW eligible_software_reviews AS
 SELECT r.id,r.software_id,r.account_id,r.rating,r.body,r.created_at,r.updated_at
 FROM software_reviews r JOIN software_profiles p ON p.identity_id=r.software_id AND p.published
 WHERE r.moderated_at IS NULL AND NOT EXISTS(SELECT 1 FROM identity_members m WHERE m.identity_id=r.software_id AND m.account_id=r.account_id);
CREATE TABLE moderation_audit (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 moderator_id uuid REFERENCES accounts(id) ON DELETE SET NULL,
 target_type text NOT NULL CHECK(target_type IN ('post','review')),
 target_id uuid NOT NULL,
 action text NOT NULL CHECK(action IN ('dismiss','hide')),
 reason text NOT NULL CHECK(length(btrim(reason)) BETWEEN 1 AND 500),
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX moderation_audit_order ON moderation_audit(created_at DESC,id DESC);
CREATE INDEX social_reports_pending ON social_reports(post_id) WHERE resolved_at IS NULL;
CREATE INDEX review_reports_pending ON software_review_reports(review_id) WHERE resolved_at IS NULL;
