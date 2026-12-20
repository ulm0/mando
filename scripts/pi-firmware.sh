#!/bin/sh
# pi-firmware.sh DIR : the Raspberry Pi boot firmware for the Zero 2 W (gpu_mem=16 picks the cut-down start_cd.elf / fixup_cd.dat), pinned, checked by sha256.
# The tag is umbral's (raspberrypi/firmware 1.20260915). Fill in the sums on the first run (scripts/pi-firmware.sh prints them) and commit them.
set -eu
DIR=${1:?usage: pi-firmware.sh DIR}
TAG=1.20260915
BASE=https://raw.githubusercontent.com/raspberrypi/firmware/$TAG/boot
for f in bootcode.bin start_cd.elf fixup_cd.dat; do
	curl -fsSL -o "$DIR/$f" "$BASE/$f"
	want=$(sed -n "s/^\([0-9a-f]*\)  $f\$/\1/p" "$(dirname "$0")/pi-firmware.sha256")
	got=$(sha256sum "$DIR/$f" | cut -d' ' -f1)
	if [ -z "$want" ]; then
		echo "pi-firmware.sh: no pinned sum for $f; got $got (add it to scripts/pi-firmware.sha256)" >&2
		exit 1
	fi
	[ "$want" = "$got" ] || { echo "pi-firmware.sh: $f sha256 $got, want $want" >&2; exit 1; }
done
