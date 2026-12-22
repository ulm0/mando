# mando

An open-source control box for a Tesla: a small Linux board behind the console, on the car's CAN bus, that the owner fully controls. Target car: Model Y (Juniper, 2025+).

## Goal

Everything an owner expects from an aftermarket control module, in the open:

- **Buttons**: physical buttons mapped to car functions.
- **Automations**: rules on what the car reports ("when X, do Y").
- **Shortcuts** for functions buried in the touchscreen menus.
- **Plug-in**: a harness on an existing connector; no cut wires, out again in minutes.
- **Yours**: no cloud, no account, no subscription; every frame the box may send is listed with its reason.

It is not there yet: today it only listens. [docs/roadmap.md](docs/roadmap.md) has the order.

Two boards, one image recipe:

| Board | SoC | Boot | Why |
|---|---|---|---|
| Raspberry Pi Zero 2 W | RP3A0 (BCM2710A1) | Pi firmware → kernel | Proven LinuxKit base (umbral). No secure boot. |
| Radxa ZERO 3W | RK3566 | Boot ROM → U-Boot + TF-A → kernel | eMMC (no card to pull) and Rockchip secure boot (not turned on yet). |

## What it does today

- `can0` comes up at 500 kbit/s in **listen-only** mode: the controller cannot ACK, send or raise error frames.
- `mando` (Go, no dependencies) reads every frame and reports every 10 s which ids it saw and how often (`-dump` prints each frame, candump style).
- Sending exists only through `can.Guard`: an allow list (`/etc/mando/tx.json`) where every id has a reason and a minimum interval. It ships empty.

Not yet: the harness, BLE key pairing (teslamotors/vehicle-command), automations, buttons, sending, the low-power wake controller. See [docs/roadmap.md](docs/roadmap.md).

## Out of scope

Nothing here disables, fools or works around driver-assistance safety features (Autopilot attention checks, lane departure, speed warnings) or unlocks paid software. Pull requests that do are closed.

## Related projects

Prior art worth reading before writing anything new. Listed as of December 2026; check each one's state before relying on it.

**Plug-in boxes**
- [ev-open-can-tools](https://github.com/ev-open-can-tools/ev-open-can-tools): a vehicle-agnostic CAN mod toolkit, where the community regrouped after the original GitLab repositories went down.

**Signals and analysis**
- [model3dbc](https://github.com/amund7/model3dbc): DBC files for the Model 3/Y, for Vector, Kvaser or Peak tools and for the community's [CANBUS-Analyzer](https://github.com/amund7/CANBUS-Analyzer) and [SavvyCAN](https://www.savvycan.com).
- ESP32-ScanMyTesla: an ESP32 as a Bluetooth CAN adapter for the Scan My Tesla app.
- [tm3-can-logger](https://github.com/k-korn/tm3-can-logger): CAN logger and live dashboard for the Model 3.

**Platforms**
- [OVMS 3](https://github.com/openvehicles/Open-Vehicle-Monitoring-System-3): open, scriptable vehicle monitoring, diagnosis and control.
- [tesberry](https://github.com/tesberry/tesberry): a Raspberry Pi in the Tesla, with a UI opened from the car's browser.
- [vehicle-command](https://github.com/teslamotors/vehicle-command): Tesla's official Go SDK for BLE key commands (roadmap step 5).

Left out on purpose: projects whose focus is unlocking FSD or defeating Autopilot attention checks (see "Out of scope"). Their hardware notes (MCP2515, the X179 connector) can still be useful references.

## Layout

| Path | What |
|---|---|
| `cmd/mando`, `internal/can` | The app: SocketCAN frames, the send guard. |
| `os/mando.yml` | The LinuxKit image, shared by both boards. |
| `images/` | The app's and `can-up`'s container images. |
| `kernel/` | Kernel config fragments; `flavor.sh BOARD` prints the lk-kernel flavor. |
| `boards/<board>/` | Device-tree overlay for the MCP2515, boot files; the Radxa's U-Boot build. |
| `scripts/build.sh` | Image for one board. `scripts/mkimg.sh`: the disk layout. `scripts/check-defaults.sh`: listen-only and an empty allow list are still the defaults. |
| `bench/spi-can/` | Bench test for a smaller, microcontroller-based box: three CAN buses on one nRF54L15. |
| `docs/` | Hardware, bus capture, threat model, secure boot, roadmap. |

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

The list is in [AGENTS.md](AGENTS.md#checks); CI (`.github/workflows/ci.yml`) runs the same.
