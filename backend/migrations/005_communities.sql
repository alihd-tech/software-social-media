CREATE TABLE software_communities (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 software_id uuid NOT NULL UNIQUE REFERENCES software_profiles(identity_id) ON DELETE CASCADE,
 title text NOT NULL CHECK(length(btrim(title)) BETWEEN 1 AND 100),
 description text NOT NULL DEFAULT '' CHECK(length(description)<=1000),
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE community_members (
 community_id uuid NOT NULL REFERENCES software_communities(id) ON DELETE CASCADE,
 identity_id uuid NOT NULL REFERENCES identities(id) ON DELETE CASCADE,
 joined_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(community_id,identity_id)
);
CREATE TABLE community_topics (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 community_id uuid NOT NULL REFERENCES software_communities(id) ON DELETE CASCADE,
 author_id uuid NOT NULL REFERENCES identities(id) ON DELETE CASCADE,
 kind text NOT NULL CHECK(kind IN ('discussion','question','feature','bug')),
 title text NOT NULL CHECK(length(btrim(title)) BETWEEN 1 AND 120),
 body text NOT NULL CHECK(length(btrim(body)) BETWEEN 1 AND 4000),
 created_at timestamptz NOT NULL DEFAULT now(),
 closed boolean NOT NULL DEFAULT false,
 deleted_at timestamptz
);
CREATE INDEX community_topics_order ON community_topics(community_id,created_at DESC,id DESC) WHERE deleted_at IS NULL;
CREATE TABLE community_replies (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 topic_id uuid NOT NULL REFERENCES community_topics(id) ON DELETE CASCADE,
 author_id uuid NOT NULL REFERENCES identities(id) ON DELETE CASCADE,
 body text NOT NULL CHECK(length(btrim(body)) BETWEEN 1 AND 2000),
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX community_replies_order ON community_replies(topic_id,created_at DESC,id DESC);
CREATE TABLE direct_conversations (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 first_identity uuid NOT NULL REFERENCES identities(id) ON DELETE CASCADE,
 second_identity uuid NOT NULL REFERENCES identities(id) ON DELETE CASCADE,
 created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE(first_identity,second_identity),
 CHECK(first_identity<second_identity)
);
CREATE TABLE direct_messages (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 conversation_id uuid NOT NULL REFERENCES direct_conversations(id) ON DELETE CASCADE,
 sender_id uuid NOT NULL REFERENCES identities(id) ON DELETE CASCADE,
 body text NOT NULL CHECK(length(btrim(body)) BETWEEN 1 AND 4000),
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX direct_messages_order ON direct_messages(conversation_id,created_at DESC,id DESC);
CREATE TABLE identity_message_blocks (
 blocker_id uuid NOT NULL REFERENCES identities(id) ON DELETE CASCADE,
 blocked_id uuid NOT NULL REFERENCES identities(id) ON DELETE CASCADE,
 PRIMARY KEY(blocker_id,blocked_id),CHECK(blocker_id<>blocked_id)
);
