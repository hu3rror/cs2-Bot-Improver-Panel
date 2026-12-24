# Verified Upstream patch catalog with a separate trust key

Panel software can install and update Upstream patches only from a verification catalog that a maintainer confirmed in game for a recorded CS2 build. The catalog is signed with a dedicated Ed25519 key and published on the `upstream-catalog` branch by a protected workflow; the panel embeds the matching public key and a seed catalog, verifies the exact remote catalog bytes before using them, and keeps the seed when the remote catalog fails or is invalid. Compatibility uses patch-specific content probes over CS2 executable sections, and installation uses the verified entry's file manifest with preflight checks, staging, setting preservation, and rollback.

## Considered Options

- Keeping the previous notice-only Upstream patch row from ADR 0001: rejected because installing by hand is error-prone, and a release tag alone does not prove compatibility with the current CS2 build. The panel software update channel remains separate.
- Reusing the Panel software mygo updater trust, signing key, or release assets: rejected because the two artifacts have different origins, verification, and publication rules; compromising one channel must not compromise the other.
- Publishing an unsigned catalog or accepting a catalog on signature or validation failure: rejected because tampered metadata could enable installation.
- Comparing whole CS2 binary hashes or requiring an exact build ID alone: rejected because minor game updates can change binaries while patch signatures still work, and a new build can leave some signatures intact while breaking others.
- Publishing from the prepare job or signing before manual gameplay verification: rejected because content probes and archive inspection cannot replace in-game verification, and the prepare job must not access the signing secret.

## Consequences

Maintainers must manually verify a patch in game before dispatching the workflow.

## Amendment: platform-keyed catalog entries

Catalog entries are keyed by release tag and **Patch platform** (`windows` or `linux`). Legacy entries without a platform normalize to `windows` during validation and merge; serialization always writes the normalized platform. A release tag can have entries for both platforms, each with its own archive manifest, markers, probes, and verification metadata, and validation requires uniqueness only per tag and platform. The panel selects an entry from the CS2 module layout: native Linux libraries prefer the Linux entry even when both layouts are present, while Windows/Proton libraries select the Windows entry. Linux archive inspection validates the full archive hash and allows an explicit archive-only ignored file list, such as `Commands.txt`, that installation never copies. Linux probes come from the gamedata `linux` keys and match signatures in ELF64 little-endian x86-64 executable sections with the same missing, ambiguous, patch-failure, and out-of-section results as Windows PE sections. The `Upstream catalog` workflow takes a `platform` input (default `windows`) and prepares and signs entries for that platform. The embedded seed catalog keeps only its verified Windows entry.
