# mando

An open box for a Tesla's CAN bus, in the spirit of the S3XY Commander: a small Linux board behind the console that listens to the car and, later, runs automations. Target car: Model Y (Juniper, 2025+).

Two boards, one image recipe:

| Board | SoC | Boot | Why |
|---|---|---|---|
| Raspberry Pi Zero 2 W | RP3A0 (BCM2710A1) | Pi firmware → kernel | Proven LinuxKit base (umbral). No secure boot. |
| Radxa ZERO 3W | RK3566 | Boot ROM → U-Boot + TF-A → kernel | eMMC (no card to pull) and Rockchip secure boot (not turned on yet). |

## What it does today

- `can0` comes up at 500 kbit/s in **listen-only** mode: the controller cannot ACK, send or raise error frames.
- `mando` (Go, no dependencies) reads every frame and reports every 10 s which ids it saw and how often (`-dump` prints each frame, candump style).
- Sending exists only through `can.Guard`: an allow list (`/etc/mando/tx.json`) where every id has a reason and a minimum interval. It ships empty.

Not yet: BLE key pairing (teslamotors/vehicle-command), automations, the low-power wake controller, the harness. See [docs/roadmap.md](docs/roadmap.md).

## Out of scope

Nothing here disables, fools or works around driver-assistance safety features (Autopilot attention checks, lane departure, speed warnings) or unlocks paid software. Pull requests that do are closed.

## Layout

| Path | What |
|---|---|
| `cmd/mando`, `internal/can` | The app: SocketCAN frames, the send guard. |
| `os/mando.yml` | The LinuxKit image, shared by both boards. |
| `images/` | The app's and `can-up`'s container images. |
| `kernel/` | Kernel config fragments; `flavor.sh BOARD` prints the lk-kernel flavor. |
| `boards/<board>/` | Device-tree overlay for the MCP2515, boot files; the Radxa's U-Boot build. |
| `scripts/build.sh` | Image for one board. `scripts/mkimg.sh`: the disk layout. |
| `docs/` | Hardware, threat model, secure boot, roadmap. |

## Build

Needs an arm64 docker daemon (a Lima VM on a Mac works) and the `linuxkit` binary.

```sh
# 1. the kernel, once per board, with lk-kernel (github.com/ulm0/lk-kernel)
sh kernel/flavor.sh radxa-zero3w > ../lk-kernel/config/lk-mando-radxa-zero3w.config
(cd ../lk-kernel && FLAVOR=mando-radxa-zero3w LINUXKIT=... ./build.sh)
#    the kernel's dtbs must carry __symbols__ (DTC_FLAGS=-@) for the overlay

# 2. the image
LINUXKIT=... KERNEL=linuxkit/kernel:<ver>-lk-mando-radxa-zero3w sh scripts/build.sh radxa-zero3w
LINUXKIT=... KERNEL=... FWCPIO=../umbral/.../fw.cpio.gz sh scripts/build.sh zero2w
```

Output: `out/<board>/mando-<board>.img` and its `.sha256`. On the Radxa, write it to the eMMC from maskrom/USB (`rkdeveloptool`) or from a microSD boot; on the Pi, to the card.

## Checks

```sh
go vet ./... && go test ./...
for b in zero2w radxa-zero3w; do dtc -@ -q -I dts -O dtb -o /dev/null boards/$b/mcp2515.dts; done
```

CI (`.github/workflows/ci.yml`) runs both.
