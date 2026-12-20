# AGENTS.md

How to work in this repository. Read README.md first; the map is there.

## Rules

- **The car comes first.** Nothing ships that can put a frame on the bus by default: can0 is listen-only, the send allow list is empty. Changing either is a reviewed change of its own, with the reason in the commit.
- **Out of scope, always**: disabling or fooling driver-assistance safety features, unlocking paid software.
- **Irreversible actions need the owner's explicit go**: fusing OTP (secure boot or keys), writing the Radxa's eMMC, connecting to a car.
- Docs are short, one page per topic, in English, updated in the same change as the code.
- Go: standard library only unless a dependency is clearly worth it. `gofmt`, `go vet`, `go test ./...` pass before a merge.
- Pins: every image by digest, every source by commit. Third-party binaries (Pi firmware, Rockchip DDR blob) are checked by sha256.

## Checks

```sh
go vet ./... && go test ./...
for b in zero2w radxa-zero3w; do dtc -@ -q -I dts -O dtb -o /dev/null boards/$b/mcp2515.dts; done
sh -n scripts/*.sh images/can-up/can-up.sh kernel/flavor.sh
```
