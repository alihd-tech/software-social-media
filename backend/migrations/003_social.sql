CREATE VIEW social_identities AS
SELECT i.id,i.kind,i.handle,i.display_name,i.bio FROM identities i
LEFT JOIN software_profiles p ON p.identity_id=i.id
WHERE i.kind<>'software' OR p.published;

CREATE TABLE social_follows (
 follower_id uuid NOT NULL REFERENCES identities(id) ON DELETE CASCADE,
 target_id uuid NOT NULL REFERENCES identities(id) ON DELETE CASCADE,
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(follower_id,target_id), CHECK(follower_id<>target_id)
);
CREATE INDEX social_follows_target ON social_follows(target_id,created_at DESC);
CREATE TABLE social_posts (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 author_id uuid NOT NULL REFERENCES identities(id) ON DELETE CASCADE,
 body text NOT NULL CHECK(length(body)<=2000),
 visibility text NOT NULL CHECK(visibility IN ('public','followers')),
 reply_to uuid REFERENCES social_posts(id) ON DELETE CASCADE,
 repost_of uuid REFERENCES social_posts(id) ON DELETE CASCADE,
 created_at timestamptz NOT NULL DEFAULT now(),
 deleted_at timestamptz,
 CHECK(reply_to IS NULL OR repost_of IS NULL),
 CHECK(length(btrim(body))>0 OR repost_of IS NOT NULL)
);
CREATE INDEX social_posts_timeline ON social_posts(created_at DESC,id DESC) WHERE deleted_at IS NULL AND reply_to IS NULL;
CREATE INDEX social_posts_author ON social_posts(author_id,created_at DESC);
CREATE INDEX social_posts_reply ON social_posts(reply_to,created_at,id) WHERE deleted_at IS NULL;
CREATE TABLE social_reactions (
 post_id uuid NOT NULL REFERENCES social_posts(id) ON DELETE CASCADE,
 identity_id uuid NOT NULL REFERENCES identities(id) ON DELETE CASCADE,
 kind text NOT NULL CHECK(kind IN ('like','love','insightful')),
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(post_id,identity_id)
);
CREATE TABLE social_bookmarks (
 account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 post_id uuid NOT NULL REFERENCES social_posts(id) ON DELETE CASCADE,
 PRIMARY KEY(account_id,post_id)
);
CREATE TABLE social_reports (
 account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 post_id uuid NOT NULL REFERENCES social_posts(id) ON DELETE CASCADE,
 reason text NOT NULL CHECK(reason IN ('spam','abuse','other')),
 created_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(account_id,post_id)
);
-- A hidden or deleted author/source hides dependent replies and reposts.
-- Replies and reposts reference original root posts only.
CREATE VIEW social_live_posts AS
SELECT p.* FROM social_posts p JOIN social_identities a ON a.id=p.author_id
LEFT JOIN social_posts parent ON parent.id=coalesce(p.reply_to,p.repost_of)
LEFT JOIN social_identities pa ON pa.id=parent.author_id
WHERE p.deleted_at IS NULL AND
 (coalesce(p.reply_to,p.repost_of) IS NULL OR (parent.deleted_at IS NULL AND pa.id IS NOT NULL AND parent.reply_to IS NULL AND parent.repost_of IS NULL));
CREATE FUNCTION social_can_read(p social_live_posts, viewer uuid) RETURNS boolean
LANGUAGE sql STABLE AS $$
 SELECT (p.visibility='public' OR p.author_id=viewer OR EXISTS(SELECT 1 FROM social_follows f WHERE f.follower_id=viewer AND f.target_id=p.author_id))
 AND (p.reply_to IS NULL OR EXISTS(
 SELECT 1 FROM social_posts root WHERE root.id=p.reply_to AND (root.visibility='public' OR root.author_id=viewer OR EXISTS(SELECT 1 FROM social_follows f WHERE f.follower_id=viewer AND f.target_id=root.author_id))
 ))
 AND (p.repost_of IS NULL OR EXISTS(SELECT 1 FROM social_posts root WHERE root.id=p.repost_of AND root.visibility='public'));
$$;
CREATE TABLE software_collections (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 name text NOT NULL CHECK(length(btrim(name)) BETWEEN 1 AND 80),
 created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(account_id,name)
);
CREATE TABLE software_collection_items (
 collection_id uuid NOT NULL REFERENCES software_collections(id) ON DELETE CASCADE,
 software_id uuid NOT NULL REFERENCES software_profiles(identity_id) ON DELETE CASCADE,
 PRIMARY KEY(collection_id,software_id)
);
CREATE INDEX software_search_terms ON software_profiles USING gin(to_tsvector('simple',tagline||' '||description||' '||category||' '||license)) WHERE published;
CREATE INDEX identity_search_terms ON identities USING gin(to_tsvector('simple',handle||' '||display_name||' '||bio));
