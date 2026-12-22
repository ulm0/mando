# Capture

Which buses does the box need? Record each one, listen-only, and look. **Nothing here is done until the owner says so** (AGENTS.md: connecting to a car).

The question: does Body CAN (cavities 4/5, SOP10 only) carry anything useful that Vehicle and Party CAN do not? If not, the box needs two buses, not three.

## Tools

- A laptop on battery with Linux, and a USB-CAN adapter that supports listen-only, its 120 Ω **off**. Isolated is better. The laptop powers it, so nothing taps the car's 12 V.
- A lead that mates with X179. The car's side is Tesla 1849225-03-B, gray, with 1.5 × 0.6 mm male terminals (Tesla's electrical reference, 2025). **The mating part number is still unknown**; do not push probes or loose wires into the connector.

## Steps

1. Find the build (SOP7 or SOP10) and check the cavities against [hardware.md](hardware.md#harness), then measure as it says.
2. Car parked. Start the adapter **before** plugging it in, and check that it says `LISTEN-ONLY`:

   ```sh
   sudo ip link set can0 up type can bitrate 500000 listen-only on
   ip -details link show can0
   ```

   If the driver refuses `listen-only`, stop: that adapter is the wrong one.
3. Connect one pair (CANH to P, CANL to N) and GND. Record with `candump -l can0`, one file per bus.
4. While recording, note the time of each action: every door, trunk, frunk, window, light, wiper, seat, stalk, scroll wheel, lock and unlock. Do each one three times.
5. If only error frames arrive, unplug. The pair or the bit rate is wrong; do not try rates on the car.

A recording can hold the VIN and the car's habits: keep it out of the repository.
