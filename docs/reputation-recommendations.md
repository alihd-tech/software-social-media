# P7: Reputation and recommendations

Reviews and endorsements belong to the authentication account, never to a switchable software or organization identity. A public review uses the account's personal profile handle and display name. One review and one endorsement per account/product; ratings are 1–5, review text is required. A material edit resets helpful votes. Helpful votes are unique per account/review and self-votes are forbidden. All current product members are excluded from reviewing, endorsing or helpful voting on their product, with read-time filtering of historical conflicts; leaving a membership can restore eligibility. Review reports are stored for future moderation, not automatically adjudicated. No proof of actual software usage, verified purchase, account-age eligibility, or sybil detection.

Public reputation includes arithmetic mean, review count, 1–5 distribution and endorsement count. Zero reviews is explicitly unrated. Only published software and eligible contributions appear.

Relationships are directed, maintainer-submitted alternative, integration or related links. Both public endpoints require published endpoints; same-category candidates are labeled similar, not guaranteed substitutes. Only an owner/admin of the source may edit. No verification of claimed integration or partnership.

Recommendations are private to the authenticated account and active identity. Seeds are followed software (identity-level), saved collections and endorsements (account-level). Already-seeded, managed and unpublished software are excluded. A category match adds 4 points, an outgoing relationship from a seed adds 3, Bayesian-smoothed normalized rating adds up to 1 (prior 5 reviews at 3 stars), and endorsements add 0.05 each capped at 1. Cold start uses rating and endorsement signals; no external AI or behavioral tracking. Top 30 with explicit reasons. No ranking calibration, diversity guarantee or abuse resistance at scale.

Verified publisher identity, domain/GitHub ownership proof, moderation review queue, review fraud controls, and verified usage remain outstanding. CI/build tests must be executed before production.
