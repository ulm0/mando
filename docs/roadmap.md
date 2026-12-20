# Roadmap

In order; each step is usable on its own.

1. **Listen** (this commit): image for both boards, can0 listen-only, the app reports ids and rates.
2. **Bring-up**: build both kernels, boot both boards, see `can0` on a bench (a second CAN node or a USB-CAN adapter sending known frames).
3. **Decode**: load DBC signals for the Model Y (community DBCs as a start, checked against the car), so the app reports speed, gear, doors, charge state instead of ids.
4. **Key**: pair the box as a BLE key with teslamotors/vehicle-command, with the least role that works; commands that the official protocol offers (trunk, climate, charge port) go that way, not over CAN.
5. **Automations**: rules on decoded signals ("when X, do Y through the official protocol"), configured from the phone over a local web page. No cloud.
6. **Wake controller**: a microcontroller (TinyGo) that stays on, watches the bus, and switches the board's power; on an AIC8800 ZERO 3W it is also the Bluetooth controller.
7. **Send** (maybe never): CAN frames through the guard, one reviewed rule at a time, never anything that touches driving or driver-assistance.
8. **Secure boot** on the Radxa (docs/secure-boot.md).
