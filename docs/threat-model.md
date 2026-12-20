# Threat model

## What is worth stealing

Once BLE pairing exists, the box holds a **key to the car**. Anyone who copies or uses it can open the car (and, depending on the key's role, drive it).

## Who

- Someone with the car for a while: a valet, a car wash, a workshop. They can pull the box out, take it home, put it back.
- Someone nearby over Bluetooth or Wi-Fi.
- A bad update or a bad allow-list rule (our own mistake), which could put frames on the car's bus.

## What protects against what

| Measure | Against | Limit |
|---|---|---|
| Read-only squashfs root, no shell, no sshd, unprivileged app | A remote foothold that persists | Does nothing against someone holding the board |
| CAN listen-only by default; send guard with an empty allow list | Our own mistakes on the bus | A rule added by hand is trusted |
| Data partition encrypted with a key tied to the board (OTP), when it exists | Reading the key off a pulled card / eMMC in another machine | Without secure boot, a foreign kernel on the SAME board can read the OTP and decrypt |
| Secure boot (Radxa only: signed U-Boot/FIT, key hash in OTP) | A foreign kernel on the same board | Not turned on yet; irreversible (docs/secure-boot.md) |
| The key's role in the car: the least that the features need | Limits what a stolen key can do | Depends on what vehicle-command allows per role |
| **Revoking the key from the car's screen** | Any of the above, after the fact | Needs the owner to notice |
| Install behind the console, not on the A-pillar | Casual removal | Obscurity |

The Zero 2 W has no secure boot: on it, the last two rows and the OTP binding are the protection. That is written here so nobody assumes more.
