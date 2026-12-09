# Qualification boundaries

| Decision | Evidence and authority |
|---|---|
| Simulator engineering | Reproducible tests with generated files, independent recovery checks and CLI/browser acceptance tests |
| Physical read-only | Operator-approved inventory, fixture-independent proof of identity and record/filemark semantics, and comparison against a write-protected reference archive |
| Physical write/append | Separate authorization for a dedicated drive and sacrificial media, profile-specific completion of the applicable HW tests, plus a fresh locally bound permit for each opening |
| Production release | Maintainer approval, accepted license, required operational evidence and signed-off compatibility restrictions |

A simulator pass supports only the software paths exercised. Production operators need an independent copy of their data. Record failed, unavailable and omitted hardware cases alongside successful cases. An operator can preserve a complete TAR and metadata pair without preserving the application database. Rebuilding a catalog must never reinstate write enrollment.

Use the [HP Ultrium worksheet](../hardware/hp-ultrium-5-candidate.md) to prepare a **separate** qualification session. See the [hardware qualification status](../hardware/README.md) for current profile availability.
