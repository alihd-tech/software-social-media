CREATE TABLE accounts (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 email text NOT NULL UNIQUE CHECK (email = lower(email)),
 password_hash text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE identities (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 kind text NOT NULL CHECK (kind IN ('user','software','organization')),
 handle text NOT NULL UNIQUE CHECK (handle ~ '^[a-z0-9][a-z0-9_]{2,29}$'),
 display_name text NOT NULL CHECK (length(display_name) BETWEEN 1 AND 80),
 bio text NOT NULL DEFAULT '' CHECK (length(bio) <= 500),
 account_id uuid UNIQUE REFERENCES accounts(id) ON DELETE CASCADE,
 created_at timestamptz NOT NULL DEFAULT now(),
 CHECK ((kind = 'user') = (account_id IS NOT NULL))
);
CREATE TABLE identity_members (
 identity_id uuid NOT NULL REFERENCES identities(id) ON DELETE CASCADE,
 account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 role text NOT NULL CHECK (role IN ('owner','admin','editor','viewer')),
 PRIMARY KEY (identity_id, account_id)
);
CREATE INDEX identity_members_account_idx ON identity_members(account_id);
CREATE TABLE sessions (
 token_hash bytea PRIMARY KEY,
 account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
 active_identity_id uuid NOT NULL,
 expires_at timestamptz NOT NULL,
 FOREIGN KEY (active_identity_id,account_id) REFERENCES identity_members(identity_id,account_id) ON DELETE CASCADE
);
CREATE INDEX sessions_expires_idx ON sessions(expires_at);
