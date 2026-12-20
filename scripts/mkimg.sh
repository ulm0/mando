#!/bin/sh
# mkimg.sh BOARD DIR : DIR/mando-BOARD.img from DIR/boot (the boot partition's files), DIR/mando-squashfs.img (the root)
# and, for the Radxa, DIR/u-boot-rockchip.bin. Runs in a container with sfdisk, dosfstools and mtools (build.sh).
#
#   zero2w        MBR. p1 FAT32 "MANDOBOOT" 256 MiB at 4 MiB (the Pi firmware reads it); p2 the squashfs root.
#   radxa-zero3w  GPT. u-boot-rockchip.bin raw at 32 KiB (sector 64, where the boot ROM looks); p1 FAT32 "MANDOBOOT" 256 MiB at 16 MiB
#                 with legacy_boot set (U-Boot's standard boot reads extlinux/extlinux.conf there); p2 the squashfs root.
# Every partition starts on a 4 MiB boundary. The root partition is the squashfs rounded up to 4 MiB, plus 4 MiB.
set -eu
BOARD=$1 D=$2
IMG=$D/mando-$BOARD.img
SQ=$D/mando-squashfs.img
[ -f "$SQ" ] || { echo "mkimg.sh: no $SQ" >&2; exit 1; }
MiB=1048576
sq_mb=$(( ($(stat -c %s "$SQ") + 4 * MiB - 1) / (4 * MiB) * 4 + 4 ))
BOOT_MB=256
case $BOARD in
zero2w) P1=4 LABEL=dos ;;
radxa-zero3w) P1=16 LABEL=gpt ;;
*) echo "mkimg.sh: unknown board $BOARD" >&2; exit 2 ;;
esac
P2=$((P1 + BOOT_MB))
TOTAL=$((P2 + sq_mb + 4))
rm -f "$IMG" && truncate -s "${TOTAL}M" "$IMG"
if [ "$LABEL" = dos ]; then
	printf 'label: dos\nstart=%dMiB, size=%dMiB, type=c, bootable\nstart=%dMiB, size=%dMiB, type=83\n' "$P1" "$BOOT_MB" "$P2" "$sq_mb" | sfdisk -q "$IMG"
else
	printf 'label: gpt\nfirst-lba: 64\nstart=%dMiB, size=%dMiB, type=EBD0A0A2-B9E5-4433-87C0-68B6B72699C7, name=MANDOBOOT, attrs="LegacyBIOSBootable"\nstart=%dMiB, size=%dMiB, type=0FC63DAF-8483-4772-8E79-3D69D8477DE4, name=MANDOROOT\n' \
		"$P1" "$BOOT_MB" "$P2" "$sq_mb" | sfdisk -q "$IMG"
	U=$D/u-boot-rockchip.bin
	[ -f "$U" ] || { echo "mkimg.sh: no $U" >&2; exit 1; }
	# the boot loader must end before p1 (and leaves the GPT's first 34 sectors alone: it starts at sector 64)
	[ $(( 32768 + $(stat -c %s "$U") )) -le $((P1 * MiB)) ] || { echo "mkimg.sh: u-boot-rockchip.bin runs into p1" >&2; exit 1; }
	dd if="$U" of="$IMG" bs=512 seek=64 conv=notrunc status=none
fi
# p1: FAT32 with the boot files, built apart and copied in
F=$D/p1.vfat
rm -f "$F" && truncate -s "${BOOT_MB}M" "$F"
mkfs.vfat -F 32 -n MANDOBOOT "$F" >/dev/null
(cd "$D/boot" && find . -type d ! -name . | sed 's|^\./||' | while read -r d; do mmd -i "$F" "::$d"; done
	find . -type f | sed 's|^\./||' | while read -r f; do mcopy -i "$F" "$f" "::$f"; done)
dd if="$F" of="$IMG" bs=$MiB seek="$P1" conv=notrunc status=none
rm -f "$F"
# p2: the root
dd if="$SQ" of="$IMG" bs=$MiB seek="$P2" conv=notrunc status=none
sha256sum "$IMG" | sed "s|$D/||" >"$IMG.sha256"
echo "mkimg.sh: $(basename "$IMG") ${TOTAL} MiB (root ${sq_mb} MiB at ${P2} MiB)"
