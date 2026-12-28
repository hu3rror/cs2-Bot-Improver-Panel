## 0.8.0

- Add a Custom difficulty recipe with Timing, Motion, and Precision sliders for both difficulty ranges.
- Set Low–Medium custom defaults to Timing 10, Motion 40, and Precision 55.
- Cache available custom difficulty ranges and refresh custom apply state and parameter help.
- Update the mygo framework to v1.0.0-beta.17 with per-platform file associations, tray automation controls, Linux GL fallback, macOS notarization and updater fixes, shorter Windows automation socket paths, and typed input, split, and drag-axis API changes.
- Omit duplicate accessible descriptions when a tooltip repeats an element name.

## 0.7.3

- Avoid stale Windows file cache entries after rapid same-size edits that preserve modification time.
- Add light and dark demo screenshots to both READMEs.

## 0.7.2

- Speed up Upstream patch inspection with parallel chunked scans and bounded memory.
- Reduce periodic refresh work by caching unchanged config, game info, and process data.
- Harden cache freshness and config parser compatibility.

## 0.7.1

- Publish `PKGBUILD` and its icon sources in Linux releases.
- Fix Linux tests on Windows so release tags pass CI.

## 0.7.0

- Add native Linux support for the panel with AppImage, deb, rpm, and PKGBUILD packages.
- Detect Linux and Windows/Proton CS2 layouts and select matching platform catalog entries.
- Support Linux Upstream patch archives, probes, and installation while keeping `Commands.txt` archive-only.
- Discover native, Flatpak, and Steam Deck Steam libraries and launch CS2 through Steam or Flatpak.
- Publish platform-keyed catalog entries from the Upstream catalog workflow.
- Refresh both READMEs and document the upstream catalog workflow.

## 0.6.0

- Back up locally modified Upstream patch files before install and update.
- Keep the three newest Pre-install file backups and show them in Settings.

## 0.5.1

- Reduce memory usage during Upstream patch verification by streaming module reads in 1 MiB chunks.
- Show failed module checks in the Upstream patch check details dialog.
- Preserve the seed catalog when catalog source initialization fails.
- Localize the panel update failure notice on the UI thread.

## 0.5.0

- Show installed Upstream patch verification in the status bar with a read-only check details dialog and install or update action.
- Show the present expected file count in the status bar Files item.

## 0.4.2

- Update the mygo framework to v1.0.0-beta.15 with Windows and Linux window, tray, scroll, and input fixes.
- Disable input method composition in the C4 timer, molotov multiplier, and bot quota numeric inputs.

## 0.4.1

- Recheck CS2 running state before Upstream patch writes and roll back on interruption.
- Reject unsafe ZIP directory entries, case-variant archive paths, malformed archive roots, and all-wildcard expected original patterns.
- Fail Upstream patch updates before writing when the existing CounterStrikeSharp core.json is malformed.

## 0.4.0

- Install and update verified Upstream patches from the Settings page.
- Verify Upstream patch compatibility with per-build signatures and content probes.
- Preserve panel-managed settings and roll back failed installations.
- Publish a signed Upstream patch catalog through a protected workflow.

## 0.3.0

- Add an Appearance setting to switch the interface between System, Light, and Dark.
- Update the mygo framework to v1.0.0-beta.14 with Windows window, tray, menu, and input fixes.
## 0.2.0

- Combine the Settings update and About cards, show activity status inline, and link both repositories.
- Show the upstream release action only for new Upstream patch tags.
- Add the application icon to the window, taskbar, executable, and tray.

## 0.1.0

- Separate Panel software updates from Upstream patch notices.
- Add signed Panel software updates through the official mygo updater.
- Give the Panel software its own version line starting at 0.1.0.
