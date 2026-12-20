# Secure boot (Radxa ZERO 3W only)

Not turned on. This page says what it would take, so the choice is made with open eyes.

Rockchip's chain: the boot ROM checks the loader against a public-key hash fused in OTP; U-Boot SPL then checks a signed FIT (U-Boot proper, TF-A, and the kernel FIT if U-Boot verifies it). Fusing is **irreversible**: a board fused with a wrong key, or with a loader that does not boot, is lost.

Order, never skipped:

1. The unsigned image boots end to end on the board: kernel, CAN, BLE, the app.
2. Signed FITs (U-Boot `CONFIG_FIT_SIGNATURE`, the key in U-Boot's DT) boot with the fuse NOT burned.
3. The loader signed with Rockchip's tooling (rkbin) boots unfused.
4. Only then, on one spare board, burn the hash. Keep the private key offline.

Experience in Radxa's forum (RK3588) says Rockchip's documented path is incomplete and parts had to be done by hand; expect the same.

The Pi Zero 2 W has no equivalent: its ROM loads `bootcode.bin` from the card unchecked. Raspberry Pi's signed boot starts with the Pi 4 / CM4 (BCM2711).
