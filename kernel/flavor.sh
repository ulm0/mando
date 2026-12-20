#!/bin/sh
# flavor.sh BOARD [UMBRAL_DIR] : print the lk-kernel flavor file for BOARD (save it as config/lk-mando-BOARD.config in lk-kernel,
# then FLAVOR=mando-BOARD ./build.sh). A later line wins over an earlier one.
#   zero2w        = umbral's zero2w flavor + can.config + zero2w.config
#   radxa-zero3w  = can.config + radxa-zero3w.config (over lk-kernel's generic lk.config + lk-aarch64.config)
set -eu
D=$(cd "$(dirname "$0")" && pwd)
case ${1:-} in
zero2w)
	U=${2:-../umbral}
	f=$U/deploy/zero2w/kernel/lk-zero2w.config
	[ -f "$f" ] || { echo "flavor.sh: umbral's $f not found (give the umbral checkout as the second argument)" >&2; exit 1; }
	echo "# mando zero2w = umbral lk-zero2w.config + mando can.config + zero2w.config"
	cat "$f" "$D/can.config" "$D/zero2w.config"
	;;
radxa-zero3w)
	echo "# mando radxa-zero3w = mando can.config + radxa-zero3w.config"
	cat "$D/can.config" "$D/radxa-zero3w.config"
	;;
*) echo "usage: flavor.sh zero2w|radxa-zero3w [UMBRAL_DIR]" >&2; exit 2 ;;
esac
