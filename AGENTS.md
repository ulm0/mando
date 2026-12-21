# AGENTS.md

How to work in this repository. Read README.md first; the map is there.

## Rules

- **The car comes first.** Nothing ships that can put a frame on the bus by default: can0 is listen-only, the send allow list is empty. Changing either is a reviewed change of its own, with the reason in the commit.
- **Out of scope, always**: disabling or fooling driver-assistance safety features, unlocking paid software.
- **Irreversible actions need the owner's explicit go**: fusing OTP (secure boot or keys), writing the Radxa's eMMC, connecting to a car. `.claude/settings.json` makes Claude Code ask before the plain forms of `rkdeveloptool`, `upgrade_tool`, `dd`, `cansend` and `cangen`: a reminder, not a guard (`sudo dd` is not caught). A prompt is not the go; the owner's words are.
- Docs are short, one page per topic, in English, updated in the same change as the code.
- Go: standard library only unless a dependency is clearly worth it. `gofmt`, `go vet`, `go test ./...` pass before a merge.
- Pins: every image by digest, every source by commit. Third-party binaries (Pi firmware, Rockchip DDR blob) are checked by sha256.

## Checks

The same as CI (`.github/workflows/ci.yml`); keep the two in step.

```sh
test -z "$(gofmt -l .)"
go vet ./... && go test ./...
CGO_ENABLED=0 GOARCH=arm64 go build -o /dev/null ./cmd/mando
sh scripts/check-defaults.sh
for b in zero2w radxa-zero3w; do dtc -@ -q -I dts -O dtb -o /dev/null boards/$b/mcp2515.dts; done
sh -n scripts/*.sh images/can-up/can-up.sh kernel/flavor.sh
```

The dtc line needs device-tree-compiler (CI installs it). `check-defaults.sh` fails if can0 stops defaulting to listen-only or the shipped allow list stops being empty.
