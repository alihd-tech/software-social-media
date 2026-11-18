# P2: Software product profiles

Every software identity receives an initially private draft profile. Migration 002 backfills existing software identities and creates a trigger for future identities. Metadata includes tagline, description, category, license, website, repository, documentation, branding URLs, up to six screenshots, technologies and supported platforms.

Published profiles are exposed by handle and in a cursor-paginated directory. Drafts are not exposed to the public. Authorized members can read drafts; owners and admins can publish or unpublish; editors can update metadata without changing visibility; viewers cannot write. Account membership remains the authorization source, independent of the active identity.

External HTTPS media and links are user-supplied and unverified; the API never downloads them. The client only opens external media on explicit user action. S3 uploads, image moderation, trusted media proxy, organization ownership/transfer, invitations, verified ownership, abuse reporting, rich search and social feed remain future work. No badge implies ownership verification.

Public routes must not be exposed on the internet before authentication abuse controls and moderation are in place. The list is UUID-cursor ordered, not a ranked discovery feed.
