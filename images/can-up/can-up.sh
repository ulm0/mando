#!/bin/sh
# can-up.sh IFACE BITRATE MODE : bring the CAN interface up. MODE is listen-only (the default and the shipped value) or normal.
# Waits up to 20 s for the interface: the MCP2515 probes over SPI after the root is mounted.
set -eu
IF=${1:-can0} RATE=${2:-500000} MODE=${3:-listen-only}
i=0
until [ -e "/sys/class/net/$IF" ]; do
	i=$((i + 1))
	[ $i -gt 100 ] && { echo "can-up: $IF never appeared (check the SPI overlay and the oscillator frequency)"; exit 0; }
	sleep 0.2
done
ip link set "$IF" down 2>/dev/null || true
case $MODE in
	listen-only) ip link set "$IF" type can bitrate "$RATE" listen-only on restart-ms 100 ;;
	normal) ip link set "$IF" type can bitrate "$RATE" listen-only off restart-ms 100 ;;
	*) echo "can-up: unknown mode $MODE"; exit 1 ;;
esac
ip link set "$IF" up
echo "can-up: $IF up at $RATE bit/s, $MODE"
