#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
ROOT=$(cd "$SCRIPT_DIR/../../../.." && pwd)
VERIFY_PANEL="$SCRIPT_DIR/verify-panel.sh"
RUNS_ROOT=${CS2BI_VERIFY_ROOT:-/tmp/cs2bi-verify}
COMPONENTS_ID=release-components
LEGACY_ID=release-legacy
EVIDENCE_ROOT="$RUNS_ROOT/release-evidence"
PKG_TMP=""

fail() {
	echo "verify-release: FAIL: $*" >&2
	exit 1
}

assert_file() {
	[[ -f $1 ]] || fail "expected file: $1"
}

assert_absent() {
	[[ ! -e $1 ]] || fail "expected absent: $1"
}

assert_text() {
	snapshot_state
	jq -e --arg s "$1" 'any(.nodes[]; ((((.label // "") | tostring) + " " + ((.value // "") | tostring) + " " + ((.description // "") | tostring)) | contains($s)))' "$LAST_JSON" >/dev/null ||
		fail "missing visible text: $1"
}

cleanup() {
	local status=$?
	if [[ -n $PKG_TMP ]]; then
		rm -rf "$PKG_TMP"
	fi
	"$VERIFY_PANEL" stop "$COMPONENTS_ID" >/dev/null 2>&1 || true
	"$VERIFY_PANEL" stop "$LEGACY_ID" >/dev/null 2>&1 || true
	exit "$status"
}
trap cleanup EXIT

set_run() {
	CUR_ID=$1
	INSTANCE="$RUNS_ROOT/$CUR_ID/instance"
	EVIDENCE="$RUNS_ROOT/$CUR_ID/evidence"
	CSGO="$INSTANCE/home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo"
	STATE_DIR="$INSTANCE/config/CS2 Bot Improver Panel"
	SKINS="$STATE_DIR/skins.json"
	LAST_JSON="$EVIDENCE/.last.json"
	mkdir -p "$EVIDENCE"
}

auto() {
	"$VERIFY_PANEL" auto "$CUR_ID" "$@"
}

snapshot_state() {
	auto snapshot --json >"$LAST_JSON"
}

node_id() {
	local role=$1 label=$2
	jq -r --arg role "$role" --arg label "$label" '[.nodes[] | select(.role == $role and (.label // "") == $label)][0].id // empty' "$LAST_JSON"
}

press_node() {
	local role=$1 label=$2 id
	for _ in 1 2 3; do
		snapshot_state
		id=$(node_id "$role" "$label")
		[[ -n $id ]] || fail "$CUR_ID: no $role named $label"
		if auto press "id=$id" >/dev/null; then
			return 0
		fi
		sleep 0.2
	done
	fail "$CUR_ID: could not press $role named $label"
}

fill_field() {
	local label=$1 value=$2 id
	snapshot_state
	id=$(node_id textField "$label")
	[[ -n $id ]] || fail "$CUR_ID: no text field named $label"
	auto fill "id=$id" "$value" >/dev/null
}

wait_text() {
	auto wait --text "$1" >/dev/null
	assert_text "$1"
}

save_state() {
	local name=$1
	snapshot_state
	cp "$LAST_JSON" "$EVIDENCE/$name.json"
	auto snapshot --full >"$EVIDENCE/$name.txt"
	auto screenshot "$EVIDENCE/$name.png" >/dev/null
}

start_run() {
	local id=$1 profile=$2
	"$VERIFY_PANEL" stop "$id" >/dev/null 2>&1 || true
	rm -rf "$RUNS_ROOT/$id"
	"$VERIFY_PANEL" start "$id" "$profile"
	"$VERIFY_PANEL" doctor "$id"
	set_run "$id"
	auto open >/dev/null
}

choose_english() {
	wait_text "Choose your language"
	press_node button "English"
	wait_text "Overview"
}

sha_file() {
	sha256sum "$1" | cut -d' ' -f1
}

run_checks() {
	mkdir -p "$EVIDENCE_ROOT"
	rm -rf "$EVIDENCE_ROOT"/*
	(
		cd "$ROOT"
		go vet ./...
		go build ./...
		go build -tags e2e ./...
	) >"$EVIDENCE_ROOT/go-checks.log" 2>&1 || {
		cat "$EVIDENCE_ROOT/go-checks.log" >&2
		fail "go vet/build failed"
	}

	local test_status pass fail_count skip_count subtest_pass subtest_fail subtest_skip
	set +e
	(cd "$ROOT" && go test ./... -count=1 -v) >"$EVIDENCE_ROOT/go-test.log" 2>&1
	test_status=$?
	set -e
	pass=$(grep -c '^--- PASS: ' "$EVIDENCE_ROOT/go-test.log" || true)
	fail_count=$(grep -c '^--- FAIL: ' "$EVIDENCE_ROOT/go-test.log" || true)
	skip_count=$(grep -c '^--- SKIP: ' "$EVIDENCE_ROOT/go-test.log" || true)
	subtest_pass=$(grep -cE '^[[:space:]]+--- PASS: ' "$EVIDENCE_ROOT/go-test.log" || true)
	subtest_fail=$(grep -cE '^[[:space:]]+--- FAIL: ' "$EVIDENCE_ROOT/go-test.log" || true)
	subtest_skip=$(grep -cE '^[[:space:]]+--- SKIP: ' "$EVIDENCE_ROOT/go-test.log" || true)
	{
		echo "command: go test ./... -count=1 -v"
		echo "exit=$test_status"
		echo "pass=$pass"
		echo "fail=$fail_count"
		echo "skip=$skip_count"
		echo "subtest_pass=$subtest_pass"
		echo "subtest_fail=$subtest_fail"
		echo "subtest_skip=$subtest_skip"
	} | tee "$EVIDENCE_ROOT/test-summary.txt"
	[[ $test_status -eq 0 && $fail_count -eq 0 ]] || fail "automated tests failed"
	grep -q '^--- PASS: TestThirdPartyNoticesIncludeLocalSkinPluginLicense' "$EVIDENCE_ROOT/go-test.log" || fail "notice test did not pass"
	grep -q '^--- PASS: TestBundledLocalSkinPluginPayloadVerifiesAndInspects' "$EVIDENCE_ROOT/go-test.log" || fail "payload test did not pass"
	grep -q '^--- PASS: TestPackagedResourcesIncludeThirdPartyNotices' "$EVIDENCE_ROOT/go-test.log" || fail "packaging test did not pass"
}

verify_packaged_notices() {
	local dir=$1 label=$2 notice license
	notice=$(find "$dir" -name THIRD_PARTY_NOTICES.md -print -quit)
	[[ -n $notice && -f $notice ]] || fail "$label: THIRD_PARTY_NOTICES.md missing from package"
	cmp -s "$ROOT/THIRD_PARTY_NOTICES.md" "$notice" || fail "$label: packaged THIRD_PARTY_NOTICES.md differs from repository copy"
	for want in "Valve Corporation" "Inventory Simulator" "MIT License" "Copyright (c) 2024 - present" "Permission is hereby granted"; do
		grep -Fq "$want" "$notice" || fail "$label: packaged notice missing: $want"
	done
	license=$(find "$dir" -name License.txt -print -quit)
	[[ -n $license && -f $license ]] || fail "$label: License.txt missing from package"
	cmp -s "$ROOT/internal/core/local_skin_plugin/License.txt" "$license" || fail "$label: packaged License.txt differs from repository copy"
	for want in "MIT License" "Copyright (c) 2024 - present" "Permission is hereby granted"; do
		grep -Fq "$want" "$license" || fail "$label: packaged license missing: $want"
	done
}

verify_package() {
	PKG_TMP=$(mktemp -d /tmp/cs2bi-package.XXXXXX)
	local version linux_tmp windows_tmp
	version=$(jq -r '.version' "$ROOT/mygo.json")
	[[ -n $version && $version != null ]] || fail "could not read version from mygo.json"
	linux_tmp="$PKG_TMP/linux"
	windows_tmp="$PKG_TMP/windows"
	mkdir -p "$linux_tmp" "$windows_tmp"
	(cd "$ROOT" && go tool mygo build -platform linux/amd64 -version "v$version" -o "$linux_tmp") >"$EVIDENCE_ROOT/package-linux-build.log" 2>&1 ||
		fail "Linux package build failed; see $EVIDENCE_ROOT/package-linux-build.log"
	(cd "$ROOT" && go tool mygo build -platform windows/amd64 -version "v$version" -skip-installer -o "$windows_tmp") >"$EVIDENCE_ROOT/package-windows-build.log" 2>&1 ||
		fail "Windows package build failed; see $EVIDENCE_ROOT/package-windows-build.log"
	local archive
	archive=$(find "$linux_tmp" -name '*-linux-amd64.tar.gz' -print -quit)
	[[ -n $archive && -f $archive ]] || fail "packaged Linux archive missing"
	mkdir -p "$linux_tmp/extract"
	tar -xzf "$archive" -C "$linux_tmp/extract"
	verify_packaged_notices "$linux_tmp/extract" linux
	local linux_notice linux_license linux_executable windows_notice windows_license windows_executable
	linux_notice=$(find "$linux_tmp/extract" -name THIRD_PARTY_NOTICES.md -print -quit)
	linux_license=$(find "$linux_tmp/extract" -name License.txt -print -quit)
	linux_executable=$(find "$linux_tmp/extract" -maxdepth 2 -type f -name 'cs2bi-panel' -print -quit)
	[[ -n $linux_executable && -x $linux_executable ]] || fail "packaged Linux executable missing"
	local windows_root="$windows_tmp/windows-amd64"
	[[ -d $windows_root ]] || fail "packaged Windows directory missing"
	verify_packaged_notices "$windows_root" windows
	windows_notice=$(find "$windows_root" -name THIRD_PARTY_NOTICES.md -print -quit)
	windows_license=$(find "$windows_root" -name License.txt -print -quit)
	windows_executable=$(find "$windows_root" -maxdepth 1 -type f -name '*.exe' -print -quit)
	[[ -n $windows_executable && -f $windows_executable ]] || fail "packaged Windows executable missing"
	{
		echo "version=$version"
		echo "linux_archive=$archive"
		echo "linux_notice=$linux_notice"
		echo "linux_license=$linux_license"
		echo "linux_executable=$linux_executable"
		echo "linux_notice_sha256=$(sha_file "$linux_notice")"
		echo "linux_license_sha256=$(sha_file "$linux_license")"
		echo "windows_root=$windows_root"
		echo "windows_notice=$windows_notice"
		echo "windows_license=$windows_license"
		echo "windows_executable=$windows_executable"
		echo "windows_notice_sha256=$(sha_file "$windows_notice")"
		echo "windows_license_sha256=$(sha_file "$windows_license")"
		echo "repository_notice_sha256=$(sha_file "$ROOT/THIRD_PARTY_NOTICES.md")"
		echo "repository_license_sha256=$(sha_file "$ROOT/internal/core/local_skin_plugin/License.txt")"
	} >"$EVIDENCE_ROOT/package-summary.txt"
}

components_flow() {
	start_run "$COMPONENTS_ID" components
	assert_file "$STATE_DIR/components/upstream-patch/manifest.json"
	assert_file "$CSGO/addons/counterstrikesharp/plugins/VerifyFixture/VerifyFixture.dll"
	assert_file "$CSGO/addons/counterstrikesharp/bin/win64/counterstrikesharp.dll"
	local fresh_gameinfo_hash
	fresh_gameinfo_hash=$(sha_file "$CSGO/gameinfo.gi")
	local fresh_localconfig="$INSTANCE/home/.steam/steam/userdata/111/config/localconfig.vdf"
	choose_english
	snapshot_state
	jq -e 'any(.nodes[]; .role == "radio" and (.label // "") == "Online play" and ((.states // []) | index("checked") != null))' "$LAST_JSON" >/dev/null || fail "fresh profile Online play radio is not selected"
	assert_absent "$fresh_localconfig"
	[[ $(sha_file "$CSGO/gameinfo.gi") == "$fresh_gameinfo_hash" ]] || fail "fresh startup wrote gameinfo.gi"
	jq -e '.mode == "online"' "$STATE_DIR/config.json" >/dev/null || fail "fresh profile mode did not follow gameinfo Online"

	press_node treeItem "Local skins"
	wait_text "Not installed"
	assert_text "Compatible"
	save_state "components-online-local-skins"

	local plugin_manifest="$STATE_DIR/components/local-skin-plugin/manifest.json"
	local config_path="$CSGO/addons/counterstrikesharp/configs/plugins/InventorySimulator/InventorySimulator.json"
	local runtime_inventory="$CSGO/addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json"
	assert_absent "$plugin_manifest"
	assert_absent "$config_path"

	press_node checkBox "Enable local skins"
	press_node checkBox "Enable local skins in Bot mode"
	press_node checkBox "Enable local skins in Bot mode"
	wait_text "Switch to Bot mode"
	assert_text "The local skin plugin only works in Bot mode. Switch this profile to Bot mode before enabling it. No changes were made."
	assert_absent "$plugin_manifest"
	assert_absent "$config_path"
	save_state "components-enable-blocked"
	press_node button "Dismiss"

	press_node treeItem "Overview"
	assert_text "Play against bots"
	press_node radio "Play against bots"
	wait_text "Mode changed"
	jq -e '.mode == "bots"' "$STATE_DIR/config.json" >/dev/null || fail "mode did not switch to bots"
	save_state "components-bots-mode"

	press_node treeItem "Local skins"
	wait_text "Compatible"
	assert_text "Not installed"
	press_node checkBox "Enable local skins in Bot mode"
	wait_text "Local skin plugin installed and enabled."
	assert_text "Enabled"
	assert_file "$plugin_manifest"
	assert_absent "$config_path"
	assert_file "$runtime_inventory"
	assert_file "$CSGO/addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll"
	grep -aq "defer-getplayers-until-hotreload" "$CSGO/addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll" ||
		fail "installed InventorySimulator plugin lacks the startup-safety patch"
	jq -e '.enabled == true and .version == "3.8.4" and (.dependencies | index("upstream-patch") != null) and (.generated_files | length == 1) and .generated_files[0].path == "addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json"' "$plugin_manifest" >/dev/null ||
		fail "local skin manifest does not own the plugin default inventory file"
	save_state "components-bot-installed"

	fill_field "Item def" 500
	fill_field "Paint" 1
	press_node button "Save skin record"
	wait_text "Skin record saved."
	assert_file "$SKINS"
	assert_file "$runtime_inventory"
	jq -e '.records["76561198000000001"].knives["3"].def == 500 and .records["76561198000000001"].knives["3"].paint == 1' "$SKINS" >/dev/null ||
		fail "saved skin record missing"
	jq -e '.["76561198000000001"].knives["3"].def == 500 and .["76561198000000001"].knives["3"].paint == 1' "$runtime_inventory" >/dev/null ||
		fail "runtime inventory does not match saved skin record"
	local skins_hash
	skins_hash=$(sha_file "$SKINS")
	save_state "components-record-saved"

	local upstream_backup_dir="$INSTANCE/config/com.cs2botimprover.panel/backups/upstream"
	jq '.version = "3.8.3" | .tag = "3.8.3" | .payload_sha256 = ("c" * 64)' "$plugin_manifest" >"$plugin_manifest.tmp"
	mv "$plugin_manifest.tmp" "$plugin_manifest"
	press_node button "Uninstall"
	wait_text "Uninstall local skin plugin"
	press_node button "Cancel"
	press_node treeItem "Overview"
	press_node treeItem "Local skins"
	wait_text "Outdated"
	assert_text "The installed Local skin plugin is outdated. Enable it to update to the bundled version."
	save_state "components-outdated-upgrade"
	jq '.user_marker = true' "$runtime_inventory" >"$runtime_inventory.tmp"
	mv "$runtime_inventory.tmp" "$runtime_inventory"
	press_node button "Uninstall"
	wait_text "Uninstall local skin plugin"
	press_node button "Cancel"
	press_node treeItem "Overview"
	press_node treeItem "Local skins"
	assert_text "Repair or reinstall the Local skin plugin."
	save_state "components-repair-needed"
	press_node button "Install now"
	wait_text "Local skin plugin installed and enabled."
	assert_text "Enabled"
	jq -e '.enabled == true and .version == "3.8.4" and .tag == "3.8.4"' "$plugin_manifest" >/dev/null ||
		fail "outdated upgrade did not update manifest version"
	jq -e '.user_marker == null and .["76561198000000001"].knives["3"].def == 500' "$runtime_inventory" >/dev/null ||
		fail "repair did not regenerate the plugin default inventory file"
	save_state "components-repaired"

	press_node button "Uninstall"
	wait_text "Uninstall local skin plugin"
	press_node button "Uninstall plugin"
	wait_text "Local skin plugin uninstalled."
	press_node button "Got it"
	assert_text "Not installed"
	assert_absent "$plugin_manifest"
	assert_absent "$config_path"
	assert_absent "$(dirname "$config_path")"
	assert_absent "$runtime_inventory"
	local upgrade_archive
	upgrade_archive=$(find "$upstream_backup_dir" -name 'uninstall-file-backup-*.zip' -print 2>/dev/null | sort | tail -n1)
	[[ -n $upgrade_archive && -f $upgrade_archive ]] || fail "modified inventory backup archive missing after repair uninstall"
	bsdtar -xOf "$upgrade_archive" "addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json" 2>/dev/null | grep -q '"user_marker": true' ||
		fail "modified inventory content missing from uninstall backup archive"
	assert_file "$SKINS"
	[[ $(sha_file "$SKINS") == "$skins_hash" ]] || fail "repair uninstall changed skins.json"
	assert_file "$CSGO/addons/counterstrikesharp/bin/win64/counterstrikesharp.dll"
	assert_file "$STATE_DIR/components/upstream-patch/manifest.json"
	save_state "components-repair-uninstall-complete"
	press_node checkBox "Enable local skins in Bot mode"
	wait_text "Local skin plugin installed and enabled."
	assert_file "$plugin_manifest"

	press_node button "Uninstall"
	wait_text "Uninstall local skin plugin"
	assert_text "Uninstall the local skin plugin?"
	assert_text "Close CS2 before continuing."
	save_state "components-uninstall-dialog"
	press_node button "Uninstall plugin"
	wait_text "Local skin plugin uninstalled."
	save_state "components-uninstalled-complete"
	press_node button "Got it"
	assert_text "Not installed"
	assert_absent "$plugin_manifest"
	assert_absent "$config_path"
	assert_absent "$runtime_inventory"
	assert_file "$SKINS"
	[[ $(sha_file "$SKINS") == "$skins_hash" ]] || fail "uninstall changed skins.json"
	assert_file "$CSGO/addons/counterstrikesharp/bin/win64/counterstrikesharp.dll"
	assert_file "$STATE_DIR/components/upstream-patch/manifest.json"
	save_state "components-uninstalled-records-preserved"

	press_node checkBox "Enable local skins in Bot mode"
	wait_text "Local skin plugin installed and enabled."
	assert_file "$plugin_manifest"
	press_node treeItem "Overview"
	press_node radio "Online play"
	wait_text "Mode changed"
	jq -e '.mode == "online"' "$STATE_DIR/config.json" >/dev/null || fail "mode did not switch to online"
	assert_absent "$plugin_manifest"
	assert_absent "$config_path"
	assert_absent "$runtime_inventory"
	assert_file "$SKINS"
	[[ $(sha_file "$SKINS") == "$skins_hash" ]] || fail "online auto-uninstall changed skins.json"
	press_node treeItem "Local skins"
	wait_text "Not installed"
	assert_text "online"
	save_state "components-online-auto-uninstalled"

	press_node treeItem "Panel settings"
	wait_text "Uninstall patch"
	assert_text "Uninstall patch"
	press_node button "Uninstall patch"
	wait_text "Uninstall Upstream patch v1.4.10-fixture?"
	assert_text "Close CS2 before continuing. Only files owned by the Upstream patch are removed"
	save_state "components-upstream-uninstall-dialog"
	press_node button "Uninstall patch"
	wait_text "Upstream patch v1.4.10-fixture uninstalled."
	save_state "components-upstream-uninstalled"
	press_node button "Got it"
	assert_absent "$CSGO/addons/counterstrikesharp/plugins/VerifyFixture/VerifyFixture.dll"
	assert_absent "$CSGO/addons/counterstrikesharp/bin/win64/counterstrikesharp.dll"
	assert_absent "$STATE_DIR/components/upstream-patch/manifest.json"
	save_state "components-upstream-uninstalled-page"
	"$VERIFY_PANEL" stop "$COMPONENTS_ID"
}

legacy_flow() {
	start_run "$LEGACY_ID" legacy
	assert_file "$INSTANCE/fixture/catalog.json"
	assert_file "$CSGO/addons/counterstrikesharp/plugins/VerifyFixture/VerifyFixture.dll"
	assert_absent "$STATE_DIR/components/upstream-patch/manifest.json"
	choose_english

	press_node treeItem "Panel settings"
	wait_text "v1.4.11-fixture"
	assert_text "Adopt legacy install"
	save_state "legacy-detected"

	press_node button "Adopt legacy install"
	wait_text "Adopt legacy Upstream patch v1.4.11-fixture?"
	assert_text "Legacy Upstream patch v1.4.11-fixture detected without a component manifest."
	assert_text "Matching"
	assert_text "Original pre-install files are unavailable for 7 files"
	assert_text "Back up current files"
	save_state "legacy-adopt-dialog"

	press_node button "Adopt and uninstall"
	wait_text "Legacy Upstream patch v1.4.11-fixture adopted and uninstalled."
	assert_absent "$CSGO/addons/counterstrikesharp/plugins/VerifyFixture/VerifyFixture.dll"
	assert_absent "$STATE_DIR/components/upstream-patch/manifest.json"
	assert_file "$CSGO/addons/counterstrikesharp/configs/core.json"
	grep -q "FollowCS2ServerGuidelines" "$CSGO/addons/counterstrikesharp/configs/core.json" || fail "pre-existing core.json was not preserved"
	assert_file "$CSGO/cfg/my_bot_rush_config.cfg"
	grep -q "bot_aim head" "$CSGO/cfg/my_bot_rush_config.cfg" || fail "pre-existing bot config was not preserved"
	assert_file "$CSGO/overrides/botprofile.vpk"
	assert_file "$CSGO/gameinfo.gi"
	local snapshot_archive
	snapshot_archive=$(find "$INSTANCE/config/com.cs2botimprover.panel/backups/upstream" -name 'uninstall-file-backup-*-v1.4.11-fixture.zip' -print -quit)
	[[ -n $snapshot_archive && -f $snapshot_archive ]] || fail "legacy adoption snapshot archive missing"
	save_state "legacy-adopted"
	"$VERIFY_PANEL" stop "$LEGACY_ID"
}

run_checks
"$VERIFY_PANEL" build
verify_package
components_flow
legacy_flow

echo "release verification passed"
echo "test summary: $EVIDENCE_ROOT/test-summary.txt"
echo "package summary: $EVIDENCE_ROOT/package-summary.txt"
echo "component flow evidence: $RUNS_ROOT/$COMPONENTS_ID/evidence"
echo "legacy flow evidence: $RUNS_ROOT/$LEGACY_ID/evidence"
