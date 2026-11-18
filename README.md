# Software Social Media

Software is a first-class social identity. People, products and organizations can publish, follow and build communities.

## Development

Requirements: Go 1.23+, Node 22, npm, Docker Compose.

1. Copy `.env.example` to `.env`. Local-only defaults are not production credentials.
2. Run `docker compose up -d postgres redis`.
3. In `backend`, run `go mod tidy`, then `go run ./cmd/migrate` and `go run ./cmd/api` (see environment example; export DATABASE_URL if not using defaults).
4. In `frontend`, run `npm install` and `npm start`. Set EXPO_PUBLIC_API_URL for a physical device (your development machine's LAN address).
5. To start the API in Docker instead, run `docker compose up --build api`.

API health: http://localhost:8080/healthz. Readiness: /readyz.
Contract: [OpenAPI](packages/contracts/openapi.yaml).

P0/P1 foundation: identity model, email/password development auth, opaque expiring sessions, member permissions, personal onboarding, identity creation/profile editing and switching. See [architecture](docs/architecture.md) for constraints and next steps. Not production-ready. Social feeds and discovery are now available as development features.

## P2 — Software products

Create a software identity in the workspace, open its Product Studio and save a private draft or publish a product profile. Published profiles appear in the public software directory. See [P2 architecture and limitations](docs/software-profiles.md).

## P3/P4 — Social and discovery

Open Activity feed or Explore software from the workspace. Migration 003 adds the social graph, posts, interactions, reports and private software collections. See [social and discovery design](docs/social-discovery.md) for privacy semantics, ranking and limitations.

## P5/P6 — Releases and community

Open Releases and community on a software identity, or Communities, Messages and Notifications on the workspace. Migration 004 adds release and notification storage; 005 adds community and messaging storage. See [architecture and limitations](docs/lifecycle-communities.md).

## P7 — Reputation and recommendations

Published software has ratings, reviews, endorsements and related products. Owners/admins manage product relationships; signed-in users can access personalized recommendations from discovery. See [P7 design and trust limitations](docs/reputation-recommendations.md).

## P8 — Operational hardening

See [production runbook](docs/production.md), standalone production Compose and local verification script. This development platform is not yet cleared for public production use.
