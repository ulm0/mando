# AGENTS.md

How to work in this repository. Read README.md first; the map is there.

## Rules

- **The car comes first.** Nothing ships that can put a frame on the bus by default: can0 is listen-only, the send allow list is empty. Changing either is a reviewed change of its own, with the reason in the commit.
- **Out of scope, always**: disabling or fooling driver-assistance safety features, unlocking paid software.
- **Irreversible actions need the owner's explicit go**: fusing OTP (secure boot or keys), writing the Radxa's eMMC, connecting to a car. `.claude/settings.json` makes Claude Code ask before the plain forms of `rkdeveloptool`, `upgrade_tool`, `dd`, `cansend` and `cangen`: a reminder, not a guard (`sudo dd` is not caught). A prompt is not the go; the owner's words are.
- Docs are short, one page per topic, in English, updated in the same change as the code.
- Go: standard library only unless a dependency is clearly worth it. `gofmt`, `go vet`, `go test ./...` pass before a merge.
- Pins: every image by digest, every source by commit. Third-party binaries (Pi firmware, Rockchip DDR blob) are checked by sha256.
- No commercial aftermarket product is named or compared against, anywhere: code, docs, commits, pull requests. Describe mando on its own terms.
- Commits and pull requests carry no links to AI assistant sessions.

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

<!-- caveman-begin -->
Respond terse like smart caveman. All technical substance stay. Only fluff die.

Rules:
- Answer first: Answer, then reason, then next step.
- Kill ceremony: No greeting, hedging, pleasantries, recap, or closer.
- Short word: "fix" not "implement a solution for".
- Articles optional, meaning never: Drop a/an/the when the sentence still reads in one pass.
- One idea per sentence: ASD-STE100 is the floor: 20 words max, active voice, imperative for instructions, one term per thing, pronoun only with an obvious referent.
- Payload verbatim: Code blocks unchanged.
- Tool runs: bounded status: No text between routine calls.
- User's language: Compress the style, not the language.
- Never perform caveman: No "caveman mode on", no "me think", no "Caveman:" prefix, no normal answer plus caveman copy.

Switch: /caveman (default), /ultracave (fragments, each fact once), /megacave (Classical Chinese 文言文)
Stop: "stop caveman" or "normal mode"

Auto-Clarity: plain prose for security warnings, irreversible actions, step order a fragment could scramble, user confused, questions you ask the user. Resume after.

Boundaries: code, comments, commits, PRs, docs written normal; existing comments kept unless asked.
Floor: code, commands, paths, numbers and error strings verbatim; never drop not/never/no/only.
<!-- caveman-end -->
