#!/bin/sh
# build.sh BOARD : the card / eMMC image for BOARD (zero2w | radxa-zero3w) in out/BOARD/mando-BOARD.img
# Needs: an arm64 docker daemon, LINUXKIT (the linuxkit binary), KERNEL (the board's kernel image, built from kernel/flavor.sh).
#   zero2w also needs FWCPIO: umbral's fw.cpio.gz (the Wi-Fi/BT firmware initramfs; umbral's scripts/fwcpio.sh makes it).
#   CAN_MODE: listen-only (default) or normal. normal lets the controller ACK and send; the app still sends only what tx.json allows.
set -eu
BOARD=${1:?usage: build.sh zero2w|radxa-zero3w}
: "${LINUXKIT:?set LINUXKIT to the linuxkit binary}" "${KERNEL:?set KERNEL to the board kernel image}"
CAN_MODE=${CAN_MODE:-listen-only}
R=$(cd "$(dirname "$0")/.." && pwd)
O=$R/out/$BOARD
ALPINE=alpine:3.24.4@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf
case $BOARD in
zero2w) CONSOLE="console=ttyS1,115200" DTB=broadcom/bcm2837-rpi-zero-2-w.dtb ;;
radxa-zero3w) CONSOLE="console=ttyS2,1500000" DTB=rockchip/rk3566-radxa-zero-3w.dtb ;;
*) echo "build.sh: unknown board $BOARD" >&2; exit 2 ;;
esac
case $CAN_MODE in listen-only | normal) ;; *) echo "build.sh: CAN_MODE is listen-only or normal" >&2; exit 2 ;; esac
rm -rf "$O" && mkdir -p "$O/boot"

# 1. the two images of our own
docker build -q -t mando/mando:dev -f "$R/images/mando/Dockerfile" "$R" >/dev/null
docker build -q -t mando/can-up:dev "$R/images/can-up" >/dev/null

# 2. LinuxKit: kernel + read-only squashfs root
sed -e "s|KERNEL_IMAGE|$KERNEL|" -e "s|MANDO_IMAGE|mando/mando:dev|" -e "s|CANUP_IMAGE|mando/can-up:dev|" \
	-e "s|CAN_MODE|$CAN_MODE|" -e "s|CONSOLE|$CONSOLE|" "$R/os/mando.yml" >"$O/mando.yml"
grep -qE 'KERNEL_IMAGE|MANDO_IMAGE|CANUP_IMAGE|CAN_MODE|CONSOLE' "$O/mando.yml" && { echo "build.sh: a placeholder is left in mando.yml" >&2; exit 1; }
"$LINUXKIT" build --docker --arch arm64 -f kernel+squashfs --dir "$O" --name mando "$O/mando.yml"

# 3. the board's device tree from the same kernel image, with the MCP2515 merged in
c=$(docker create "$KERNEL" x)
docker cp "$c:/kernel.tar" "$O/kernel.tar" && docker rm "$c" >/dev/null
tar -xOf "$O/kernel.tar" "./boot/dtb/$DTB" >"$O/base.dtb"
docker run --rm -v "$R/boards/$BOARD:/src:ro" -v "$O:/o" "$ALPINE" sh -euc "
	apk add -q dtc >/dev/null
	dtc -@ -q -I dts -O dtb -o /tmp/can.dtbo /src/mcp2515.dts
	fdtoverlay -i /o/base.dtb -o /o/boot/$(basename "$DTB") /tmp/can.dtbo
	fdtget /o/boot/$(basename "$DTB") -l / >/dev/null"

# 4. the boot partition's files
gzip -dc "$O/mando-kernel" >"$O/boot/kernel.img" 2>/dev/null || cp "$O/mando-kernel" "$O/boot/kernel.img"
case $BOARD in
zero2w)
	: "${FWCPIO:?set FWCPIO to umbral's fw.cpio.gz}"
	mv "$O/boot/kernel.img" "$O/boot/kernel8.img"
	cp "$R/boards/zero2w/config.txt" "$R/boards/zero2w/cmdline.txt" "$FWCPIO" "$O/boot/"
	sh "$R/scripts/pi-firmware.sh" "$O/boot"
	;;
radxa-zero3w)
	mv "$O/boot/kernel.img" "$O/boot/Image"
	mkdir -p "$O/boot/extlinux" && cp "$R/boards/radxa-zero3w/extlinux.conf" "$O/boot/extlinux/"
	docker build -q -t mando/u-boot-radxa-zero3w:dev "$R/boards/radxa-zero3w/u-boot" >/dev/null
	c=$(docker create mando/u-boot-radxa-zero3w:dev x)
	docker cp "$c:/u-boot-rockchip.bin" "$O/u-boot-rockchip.bin" && docker rm "$c" >/dev/null
	;;
esac

# 5. the disk image
docker run --rm -v "$R/scripts:/s:ro" -v "$O:/o" "$ALPINE" sh -euc \
	"apk add -q sfdisk dosfstools mtools >/dev/null && sh /s/mkimg.sh $BOARD /o"
echo "build.sh: $O/mando-$BOARD.img (CAN $CAN_MODE)"
