# Roadmap

The goal is in the README: buttons, automations and shortcuts for the car, plug-in and fully open. In order; each step is usable on its own.

1. **Listen** (done): image for both boards, can0 listen-only, the app reports ids and rates.
2. **Bring-up**: build both kernels, boot both boards, see `can0` on a bench (a second CAN node or a USB-CAN adapter sending known frames).
3. **Harness**: a plug-in harness for an existing connector in the car (power and CAN), no cut wires. Connecting to a car needs the owner's go (AGENTS.md).
4. **Decode**: load DBC signals for the Model Y (community DBCs as a start, checked against the car), so the app reports speed, gear, doors, charge state instead of ids.
5. **Key**: pair the box as a BLE key with teslamotors/vehicle-command, with the least role that works; commands that the official protocol offers (trunk, climate, charge port) go that way, not over CAN.
6. **Automations**: rules on decoded signals ("when X, do Y"), configured from the phone over a local web page. No cloud.
7. **Buttons**: physical buttons (wired or BLE) mapped to the same actions as the automations.
8. **Send**: CAN frames for the functions the official protocol does not offer. Every id goes through the guard and is a reviewed change of its own: its reason, its minimum interval, checked on the bench before the car. Never anything that touches driving or driver-assistance. The shipped allow list stays empty; the owner turns rules on.
9. **Wake controller**: a microcontroller (TinyGo) that stays on, watches the bus, and switches the board's power; on an AIC8800 ZERO 3W it is also the Bluetooth controller.
10. **Secure boot** on the Radxa (docs/secure-boot.md).
