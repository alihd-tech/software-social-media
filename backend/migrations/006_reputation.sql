CREATE TABLE software_reviews (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 software_id uuid NOT NULL REFERENCES software_profiles(identity_id) ON DELETE CASCADE,
 account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 rating smallint NOT NULL CHECK(rating BETWEEN 1 AND 5),
 body text NOT NULL CHECK(length(btrim(body)) BETWEEN 1 AND 2000),
 created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(software_id,account_id)
);
CREATE INDEX software_reviews_timeline ON software_reviews(software_id,created_at DESC,id DESC);
CREATE TABLE software_review_helpful (
 review_id uuid NOT NULL REFERENCES software_reviews(id) ON DELETE CASCADE,
 account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 PRIMARY KEY(review_id,account_id)
);
CREATE TABLE software_endorsements (
 software_id uuid NOT NULL REFERENCES software_profiles(identity_id) ON DELETE CASCADE,
 account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(software_id,account_id)
);
CREATE TABLE software_review_reports (
 review_id uuid NOT NULL REFERENCES software_reviews(id) ON DELETE CASCADE,
 account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 reason text NOT NULL CHECK(reason IN ('spam','abuse','conflict','other')),
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(review_id,account_id)
);
CREATE TABLE software_relationships (
 software_id uuid NOT NULL REFERENCES software_profiles(identity_id) ON DELETE CASCADE,
 target_id uuid NOT NULL REFERENCES software_profiles(identity_id) ON DELETE CASCADE,
 kind text NOT NULL CHECK(kind IN ('alternative','integration','related')),
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(software_id,target_id,kind),
 CHECK(software_id<>target_id)
);
CREATE INDEX software_relationships_target ON software_relationships(target_id,kind);
-- Exclude current product members even if they reviewed before joining.
CREATE VIEW eligible_software_reviews AS
 SELECT r.* FROM software_reviews r JOIN software_profiles p ON p.identity_id=r.software_id AND p.published
 WHERE NOT EXISTS(SELECT 1 FROM identity_members m WHERE m.identity_id=r.software_id AND m.account_id=r.account_id);
CREATE VIEW eligible_software_endorsements AS
 SELECT e.* FROM software_endorsements e JOIN software_profiles p ON p.identity_id=e.software_id AND p.published
 WHERE NOT EXISTS(SELECT 1 FROM identity_members m WHERE m.identity_id=e.software_id AND m.account_id=e.account_id);
CREATE VIEW eligible_review_helpful AS
 SELECT h.* FROM software_review_helpful h JOIN eligible_software_reviews r ON r.id=h.review_id
 WHERE h.account_id<>r.account_id AND NOT EXISTS(SELECT 1 FROM identity_members m WHERE m.identity_id=r.software_id AND m.account_id=h.account_id);
