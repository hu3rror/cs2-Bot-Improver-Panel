#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
ROOT=$(cd "$SCRIPT_DIR/../../../.." && pwd)
RUNS_ROOT=${CS2BI_VERIFY_ROOT:-/tmp/cs2bi-verify}
TOOLS="$RUNS_ROOT/tools"
E2E_BIN="$TOOLS/cs2bi-panel-e2e"
AUD_BIN="$TOOLS/mygo-automation"
FIXTURE_BIN="$TOOLS/verifyfixture"

usage() {
	cat <<'EOF'
usage: verify-panel.sh <command> [run-id] [args...]

  build                    build the e2e app binary and matching mygo-automation
  start <run-id> [profile] create a fresh isolated instance (baseline, components, legacy) and launch it
  doctor <run-id>          read-only health check for an instance
  auto <run-id> <args...>  run mygo-automation with the instance env and session
  evidence <run-id>        print (and create) the run's evidence directory
  stop <run-id>            close the session, stop the app, remove scratch state

Environment: CS2BI_VERIFY_ROOT overrides the default /tmp/cs2bi-verify root.
EOF
}

need_id() {
	local id=${1:-}
	if [[ ! $id =~ ^[A-Za-z0-9._-]+$ ]]; then
		echo "invalid or missing run id: use letters, digits, dot, underscore, hyphen" >&2
		exit 2
	fi
}

load_run() {
	local id=$1
	need_id "$id"
	ID=$id
	RUN_DIR="$RUNS_ROOT/$ID"
	INSTANCE="$RUN_DIR/instance"
	EVIDENCE="$RUN_DIR/evidence"
	SOCKET="$INSTANCE/automation.sock"
	CSGO="$INSTANCE/home/.steam/steam/steamapps/common/Counter-Strike Global Offensive/game/csgo"
}

require_tools() {
	if [[ ! -x $E2E_BIN || ! -x $AUD_BIN || ! -x $FIXTURE_BIN ]]; then
		echo "missing tools under $TOOLS; run: $0 build" >&2
		exit 1
	fi
}

run_env() {
	export HOME="$INSTANCE/home"
	export XDG_CONFIG_HOME="$INSTANCE/config"
	export XDG_CACHE_HOME="$INSTANCE/cache"
	export XDG_RUNTIME_DIR="$INSTANCE/runtime"
	export MYGO_AUTOMATION="$SOCKET"
	export MYGO_AUTOMATION_SESSION="${MYGO_AUTOMATION_SESSION:-verify-$ID}"
}

build_app() {
	mkdir -p "$TOOLS"
	(cd "$ROOT" && go build -tags e2e -o "$E2E_BIN" .)
	(cd "$ROOT" && go build -o "$AUD_BIN" github.com/egoist/mygo/plugins/automation/cmd/mygo-automation)
	(cd "$ROOT" && go build -o "$FIXTURE_BIN" ./tools/verifyfixture)
	echo "built $E2E_BIN"
	echo "built $AUD_BIN"
	echo "built $FIXTURE_BIN"
}

seed_fixture() {
	mkdir -p "$CSGO/cfg" "$CSGO/overrides/Low" "$CSGO/overrides/Medium" "$CSGO/overrides/High" \
		"$CSGO/addons/counterstrikesharp/configs"
	cat >"$CSGO/gameinfo.gi" <<'EOF'
SearchPaths
{
	Game_LowViolence	csgo_lv // Perfect World content override

	Game	csgo
	Game	core
}
EOF
	: >"$CSGO/pak01_dir.vpk"
	cat >"$CSGO/cfg/my_bot_normal_config.cfg" <<'EOF'
sv_cheats 1
bot_aim head
bot_nades more
bh_identity_mode player
bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 1
mp_overtime_enable 1
mp_friendlyfire 0
mp_solid_enemies 0
sv_enablebunnyhopping 0
sv_autobunnyhopping 0
mp_c4timer 40
inferno_damage 20
inferno_damage_ct 20
mp_drop_knife_enable 1
bind \ "subclass_create 500;subclass_create 503"
EOF
	cp "$CSGO/cfg/my_bot_normal_config.cfg" "$CSGO/cfg/my_bot_ffa_config.cfg"
	cp "$CSGO/cfg/my_bot_normal_config.cfg" "$CSGO/cfg/my_bot_rush_config.cfg"
	printf 'profile Low' >"$CSGO/overrides/Low/botprofile.vpk"
	printf 'profile Medium' >"$CSGO/overrides/Medium/botprofile.vpk"
	printf 'profile High' >"$CSGO/overrides/High/botprofile.vpk"
	printf 'profile Medium' >"$CSGO/overrides/botprofile.vpk"
	printf '{"FollowCS2ServerGuidelines": true}' >"$CSGO/addons/counterstrikesharp/configs/core.json"
}

start_app() {
	local id=$1
	local profile=${2:-baseline}
	load_run "$id"
	require_tools
	if [[ -f $INSTANCE/app.pid ]]; then
		local old
		old=$(cat "$INSTANCE/app.pid" 2>/dev/null || true)
		if [[ -n $old ]] && kill -0 "$old" 2>/dev/null; then
			echo "instance $id is already running (pid $old); stop it first" >&2
			exit 1
		fi
	fi
	rm -rf "$INSTANCE"
	mkdir -p "$INSTANCE/home" "$INSTANCE/config" "$INSTANCE/cache" "$INSTANCE/runtime"
	chmod 700 "$INSTANCE/runtime"
	mkdir -p "$EVIDENCE"
	seed_fixture
	"$FIXTURE_BIN" -instance "$INSTANCE" -csgo "$CSGO" -profile "$profile"
	local catalog_env=()
	if [[ $profile == legacy ]]; then
		catalog_env=("CS2BI_E2E_CATALOG=$INSTANCE/fixture/catalog.json")
	elif [[ $profile == components ]]; then
		local marker="$CSGO/addons/counterstrikesharp/plugins/VerifyFixture/VerifyFixture.dll"
		local marker_size marker_sha asset_sha probe_sha
		marker_size=$(stat -c%s "$marker")
		marker_sha=$(sha256sum "$marker" | cut -d' ' -f1)
		asset_sha=$(printf 'fixture-asset' | sha256sum | cut -d' ' -f1)
		probe_sha=$(printf '%s' '[{"name":"verify-fixture-probe","module":"server.dll","pattern":"DE AD BE EF"}]' | sha256sum | cut -d' ' -f1)
		mkdir -p "$INSTANCE/fixture"
		cat >"$INSTANCE/fixture/catalog.json" <<EOF
{
  "version": 1,
  "entries": [
    {
      "tag": "v1.4.10-fixture",
      "platform": "windows",
      "asset": {
        "name": "verify-fixture-patch.zip",
        "url": "https://example.invalid/verify-fixture-patch.zip",
        "size": 1,
        "sha256": "$asset_sha"
      },
      "files": [
        { "path": "addons/counterstrikesharp/plugins/VerifyFixture/VerifyFixture.dll", "size": $marker_size, "sha256": "$marker_sha" }
      ],
      "markers": [
        { "path": "addons/counterstrikesharp/plugins/VerifyFixture/VerifyFixture.dll", "size": $marker_size, "sha256": "$marker_sha" }
      ],
      "probes": [
        { "name": "verify-fixture-probe", "module": "server.dll", "pattern": "DE AD BE EF" }
      ],
      "verification": {
        "build_id": "27459479",
        "patch_version": "1.42.0.2",
        "source_revision": "11349698",
        "probe_set_sha256": "$probe_sha"
      }
    }
  ]
}
EOF
		catalog_env=("CS2BI_E2E_CATALOG=$INSTANCE/fixture/catalog.json")
	fi
	nohup env \
		HOME="$INSTANCE/home" \
		XDG_CONFIG_HOME="$INSTANCE/config" \
		XDG_CACHE_HOME="$INSTANCE/cache" \
		XDG_RUNTIME_DIR="$INSTANCE/runtime" \
		MYGO_AUTOMATION="$SOCKET" \
		"${catalog_env[@]}" \
		"$E2E_BIN" </dev/null >"$INSTANCE/app.log" 2>&1 &
	local pid=$!
	echo "$pid" >"$INSTANCE/app.pid"
	for _ in $(seq 1 100); do
		if [[ -S $SOCKET ]]; then
			echo "started $id pid=$pid"
			echo "socket=$SOCKET"
			echo "evidence=$EVIDENCE"
			return 0
		fi
		if ! kill -0 "$pid" 2>/dev/null; then
			echo "app exited before creating $SOCKET" >&2
			cat "$INSTANCE/app.log" >&2 || true
			exit 1
		fi
		sleep 0.1
	done
	echo "timed out waiting for $SOCKET" >&2
	cat "$INSTANCE/app.log" >&2 || true
	stop_app "$id" >/dev/null 2>&1 || true
	exit 1
}

run_auto() {
	local id=$1
	shift
	load_run "$id"
	require_tools
	if [[ ! -S $SOCKET ]]; then
		echo "no automation socket at $SOCKET; is instance $id started?" >&2
		exit 1
	fi
	run_env
	"$AUD_BIN" "$@"
}

doctor_app() {
	local id=$1
	load_run "$id"
	require_tools
	local failed=0
	local pid=""
	if [[ -f $INSTANCE/app.pid ]]; then
		pid=$(cat "$INSTANCE/app.pid")
	fi
	if [[ -n $pid ]] && kill -0 "$pid" 2>/dev/null; then
		echo "ok: process $pid is alive"
		local cmdline
		cmdline=$(tr '\0' ' ' <"/proc/$pid/cmdline" 2>/dev/null || true)
		if [[ $cmdline == *"$E2E_BIN"* ]]; then
			echo "ok: process is $E2E_BIN"
		else
			echo "fail: process is not $E2E_BIN ($cmdline)" >&2
			failed=1
		fi
	else
		echo "fail: no live process recorded in $INSTANCE/app.pid" >&2
		failed=1
	fi
	if [[ -S $SOCKET ]]; then
		echo "ok: socket $SOCKET exists"
	else
		echo "fail: socket $SOCKET missing" >&2
		failed=1
	fi
	local want got
	want=$(cd "$ROOT" && go list -m -f '{{.Version}}' github.com/egoist/mygo)
	got=$("$AUD_BIN" version)
	if [[ $want == "$got" ]]; then
		echo "ok: mygo-automation matches module mygo $want"
	else
		echo "fail: mygo-automation $got != module mygo $want" >&2
		failed=1
	fi
	if [[ -f $CSGO/gameinfo.gi ]]; then
		echo "ok: seeded CS2 fixture at $CSGO"
	else
		echo "fail: seeded CS2 fixture missing" >&2
		failed=1
	fi
	local windows=""
	if windows=$(MYGO_AUTOMATION_SESSION="doctor-$ID" run_auto "$id" open 2>&1); then
		if windows=$(MYGO_AUTOMATION_SESSION="doctor-$ID" run_auto "$id" windows 2>&1) && [[ $windows == *"CS2 Bot Improver Panel"* ]]; then
			echo "ok: automation answers; window CS2 Bot Improver Panel"
		else
			echo "fail: automation answered without the app window: $windows" >&2
			failed=1
		fi
	else
		echo "fail: automation attach failed: $windows" >&2
		failed=1
	fi
	if [[ $failed -ne 0 ]]; then
		echo "doctor: FAILED" >&2
		return 1
	fi
	echo "doctor: OK"
}

stop_app() {
	local id=$1
	load_run "$id"
	local pid=""
	if [[ -f $INSTANCE/app.pid ]]; then
		pid=$(cat "$INSTANCE/app.pid" 2>/dev/null || true)
	fi
	if [[ -n $pid ]] && kill -0 "$pid" 2>/dev/null; then
		if [[ -x $AUD_BIN && -S $SOCKET ]]; then
			run_env
			"$AUD_BIN" close >/dev/null 2>&1 || true
		fi
		kill -TERM "$pid" 2>/dev/null || true
		for _ in $(seq 1 50); do
			if ! kill -0 "$pid" 2>/dev/null; then
				break
			fi
			sleep 0.1
		done
		if kill -0 "$pid" 2>/dev/null; then
			kill -KILL "$pid" 2>/dev/null || true
		fi
	fi
	rm -rf "$INSTANCE"
	mkdir -p "$EVIDENCE"
	echo "stopped $id; evidence kept at $EVIDENCE"
}

cmd=${1:-}
shift || true
case "$cmd" in
build) build_app ;;
start) start_app "${1:-}" "${2:-baseline}" ;;
doctor) doctor_app "${1:-}" ;;
auto)
	id=${1:-}
	shift || true
	if [[ $# -eq 0 ]]; then
		echo "usage: verify-panel.sh auto <run-id> <mygo-automation args...>" >&2
		exit 2
	fi
	run_auto "$id" "$@"
	;;
evidence)
	load_run "${1:-}"
	mkdir -p "$EVIDENCE"
	echo "$EVIDENCE"
	;;
stop) stop_app "${1:-}" ;;
-h | --help | help)
	usage
	;;
*)
	usage >&2
	exit 2
	;;
esac
