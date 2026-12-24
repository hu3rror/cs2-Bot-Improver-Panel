# Upstream patch catalog

The panel reads `verified.json` and `verified.json.sig` from the `upstream-catalog` branch through `https://raw.githubusercontent.com/hu3rror/cs2-Bot-Improver-Panel/upstream-catalog/verified.json`. The panel embeds the catalog public key and the initial seed catalog.

Maintainers publish entries with the `Upstream catalog` workflow (`.github/workflows/upstream-catalog.yml`):

1. Verify the Upstream patch in game on the recorded CS2 build.
2. Configure the repository's protected `upstream-verified` GitHub Environment with required reviewers, deployment restricted to the default branch, and an `UPSTREAM_CATALOG_PRIVATE_KEY` secret separate from `MYGO_UPDATER_PRIVATE_KEY`.
3. Dispatch the workflow with the release tag, platform (`windows` or `linux`, default `windows`), build ID, optional `steam.inf` fields, and the manual in-game verification confirmation. The default archive asset is `CS2BotImprover.zip` for Windows and `CS2BotImprover_for_Linux.zip` for Linux.
4. Approve the protected `publish` job. It merges the prepared entry, signs the exact catalog bytes, verifies the signature with the embedded public key, and pushes only `verified.json` and `verified.json.sig` to the `upstream-catalog` branch.

Catalog tooling uses the same core validation as the panel:

```sh
go run ./tools/catalog prepare -archive patch.zip -tag v1.4.10 -platform windows -build-id 27459479 -out entry.json
go run ./tools/catalog merge -base verified.json -update entry.json -out verified.json
go run ./tools/catalog sign -catalog verified.json -out verified.json.sig
go run ./tools/catalog verify -catalog verified.json -signature verified.json.sig
go run ./tools/catalog keygen -private-out private.key -public-out public.key
```

`sign` reads `UPSTREAM_CATALOG_PRIVATE_KEY`; `verify` uses the embedded public key unless `-public-key` is passed.
