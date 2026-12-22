# Separate Panel software updates from Upstream patch notices

Panel software and Upstream patches change on different schedules, but the panel reported the upstream release tag as its own version and opened the upstream release page from its update button. The Panel software now has its own semantic version starting at 0.1.0, release tags, and signed mygo update channel. Upstream patches remain an informational row showing the latest upstream tag and a release link.

## Considered Options

- Keeping one update channel and comparing the upstream tag with the panel version: rejected because the two version lines are unrelated and the comparison produced false update claims.
- Downloading and installing Upstream patches inside the panel: rejected for this change because it requires installed-version detection, extraction, overwriting, and backup of game files. The panel keeps only a notice and link.

## Consequences

The panel never claims knowledge of the installed Upstream patch version. Publishing a Panel software release requires a panel version tag and the mygo signing secret.
