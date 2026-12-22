# Verified Upstream patch catalog with a separate trust key

Panel software can install and update Upstream patches only from a verification catalog that a maintainer confirmed in game for a recorded CS2 build. The catalog is signed with a dedicated Ed25519 key and published on the `upstream-catalog` branch by a protected workflow; the panel embeds the matching public key and a seed catalog, verifies the exact remote catalog bytes before using them, and keeps the seed when the remote catalog fails or is invalid. Compatibility uses patch-specific content probes over CS2 executable sections, and installation uses the verified entry's file manifest with preflight checks, staging, setting preservation, and rollback.

## Considered Options

- Keeping the previous notice-only Upstream patch row from ADR 0001: rejected because installing by hand is error-prone, and a release tag alone does not prove compatibility with the current CS2 build. The panel software update channel remains separate.
- Reusing the Panel software mygo updater trust, signing key, or release assets: rejected because the two artifacts have different origins, verification, and publication rules; compromising one channel must not compromise the other.
- Publishing an unsigned catalog or accepting a catalog on signature or validation failure: rejected because tampered metadata could enable installation.
- Comparing whole CS2 binary hashes or requiring an exact build ID alone: rejected because minor game updates can change binaries while patch signatures still work, and a new build can leave some signatures intact while breaking others.
- Publishing from the prepare job or signing before manual gameplay verification: rejected because content probes and archive inspection cannot replace in-game verification, and the prepare job must not access the signing secret.

## Consequences

The `upstream-catalog` branch contains only the verified catalog JSON and its detached signature. The repository must provide the protected `upstream-verified` GitHub Environment with required reviewers and deployment limited to the default branch, plus the `UPSTREAM_CATALOG_PRIVATE_KEY` environment secret, which is separate from `MYGO_UPDATER_PRIVATE_KEY`. Maintainers must manually verify a patch in game before dispatching the workflow. ADR 0001 is removed because its install restriction and no-installed-version claim no longer apply; its separation between Panel software releases and Upstream patches still holds.
