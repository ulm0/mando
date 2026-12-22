#!/bin/sh
# check-defaults.sh : fails if the shipped state could put a frame on the bus (AGENTS.md, "The car comes first").
# Changing what this checks is a reviewed change of its own: edit this script in the same commit, with the reason.
# A tripwire on whole lines, not proof: a later line that overrides one of them is not seen.
set -eu
R=$(cd "$(dirname "$0")/.." && pwd)
fail() { echo "check-defaults: $1" >&2; exit 1; }
grep -qxF 'CAN_MODE=${CAN_MODE:-listen-only}' "$R/scripts/build.sh" || fail "build.sh: CAN_MODE no longer defaults to listen-only"
grep -qxF 'IF=${1:-can0} RATE=${2:-500000} MODE=${3:-listen-only}' "$R/images/can-up/can-up.sh" || fail "can-up.sh: MODE no longer defaults to listen-only"
grep -qxF "RUN mkdir -p /out/etc/mando && printf '{\"rules\":[]}\\n' > /out/etc/mando/tx.json" "$R/images/mando/Dockerfile" || fail "images/mando/Dockerfile: the shipped tx.json is no longer empty"
grep -qF 'err = can_set_mode(bus[i], CAN_MODE_LISTENONLY);' "$R/bench/spi-can/main.c" || fail "bench/spi-can: no longer listen-only"
! grep -rq 'can_send' "$R/bench/spi-can" --include='*.c' || fail "bench/spi-can: sends"
echo "check-defaults: listen-only, empty allow list"
