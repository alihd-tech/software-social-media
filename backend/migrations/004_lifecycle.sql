CREATE TABLE software_releases (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 software_id uuid NOT NULL REFERENCES software_profiles(identity_id) ON DELETE CASCADE,
 version text NOT NULL CHECK(length(version) BETWEEN 1 AND 100),
 title text NOT NULL CHECK(length(title) BETWEEN 1 AND 200),
 notes text NOT NULL DEFAULT '' CHECK(length(notes)<=10000),
 source text NOT NULL CHECK(source IN ('manual','github')),
 source_key text NOT NULL DEFAULT '',
 release_url text NOT NULL DEFAULT '',
 prerelease boolean NOT NULL DEFAULT false,
 released_at timestamptz NOT NULL DEFAULT now(),
 announcement_id uuid REFERENCES social_posts(id) ON DELETE SET NULL,
 UNIQUE(software_id,version)
);
CREATE INDEX software_releases_timeline ON software_releases(software_id,released_at DESC,id DESC);
CREATE TABLE software_github_connections (
 software_id uuid PRIMARY KEY REFERENCES software_profiles(identity_id) ON DELETE CASCADE,
 repository text NOT NULL,
 connected_at timestamptz NOT NULL DEFAULT now(),
 last_sync_at timestamptz
);
CREATE TABLE identity_notifications (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 recipient_id uuid NOT NULL REFERENCES identities(id) ON DELETE CASCADE,
 actor_id uuid REFERENCES identities(id) ON DELETE CASCADE,
 kind text NOT NULL CHECK(kind IN ('follow','reaction','reply','mention','release','message','community')),
 subject_id uuid,
 created_at timestamptz NOT NULL DEFAULT now(),
 read_at timestamptz
);
CREATE INDEX identity_notifications_recipient ON identity_notifications(recipient_id,created_at DESC,id DESC);
