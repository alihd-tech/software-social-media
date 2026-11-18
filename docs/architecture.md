# Architecture decisions

- Modular Go monolith, PostgreSQL as authoritative storage. Redis reserved for future cache/jobs; no dependency on Redis yet.
- Accounts authenticate; identities act. Personal identity has one account; software and organization identities are owned via membership. A session's active identity must belong to its account, enforced by a composite foreign key. Role checks remain server-side.
- REST versioned at /v1. Sequential embedded SQL migrations run under an advisory transaction lock. No destructive down migration.
- Native client uses Expo SecureStore for opaque session tokens. Web uses memory-only tokens (reload requires login). TLS mandatory outside loopback development.
- Password authentication is an initial development implementation; bcrypt cost 12, opaque 256-bit tokens hashed at rest, seven-day expiry and revocation. Before any public deployment: rate limits and abuse protections, email verification, recovery, OAuth/OIDC and passkeys, session cleanup, security audit, web session strategy, authorization integration tests.
- Future: organization-managed products, invitations, ownership transfer, public profile routes, media, feed, search, real-time, notifications, S3, Redis workers. No stub API should imply these features are implemented.
- Initial dependency versions are baseline selections, not claims of latest versions. Generate and review go.sum and package-lock.json before enabling required CI; upgrade and audit dependencies before production.
