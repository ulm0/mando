# Hardware

## CAN

An MCP2515 (or MCP2518FD) with a 3.3 V-compatible transceiver, on the 40-pin header wired like a Raspberry Pi CAN HAT:

| Header pin | Signal | Zero 2 W | ZERO 3W |
|---|---|---|---|
| 19 | MOSI | GPIO10 | SPI3_MOSI_M1 (GPIO4_C3) |
| 21 | MISO | GPIO9 | SPI3_MISO_M1 (GPIO4_C5) |
| 23 | SCLK | GPIO11 | SPI3_CLK_M1 (GPIO4_C2) |
| 24 | CS0 | GPIO8 | SPI3_CS0_M1 (GPIO4_C6) |
| 22 | INT | GPIO25 | **unchecked** (the overlay has GPIO3_C1 as a placeholder) |

The SPI3 M1 pin functions are confirmed in mainline `rk3568-pinctrl.dtsi`; that they reach header pins 19/21/23/24, and which GPIO pin 22 is, must be read from the ZERO 3W schematic before the first boot.

The overlays' `clock-frequency` must equal the module's crystal (8, 12 or 16 MHz): a wrong value gives a wrong bit rate and, in normal mode, error frames on the car's bus. Listen-only mode protects the bus from that mistake.

Both overlays were applied with `fdtoverlay` to mainline device trees (Linux 7.4-rc8, 2026-12-19): the `can@0` node lands under `spi@7e204000` (Pi) and `spi@fe640000` (Radxa).

## Bluetooth on the ZERO 3W

The board shipped with two radios: early units an AP6212 (Broadcom: mainline brcmfmac and `BT_HCIUART_BCM`, as on the Zero 2 W), later units the Radxa Wireless Module D8 (AIC8800), which has **no mainline driver**. The kernel here builds the Broadcom path only. On an AIC8800 board, Bluetooth comes from an external HCI controller on a UART (an nRF52 or ESP32 with HCI firmware), which can also be the low-power wake controller.

First thing on a new board: boot it once and read `dmesg` (or U-Boot's SDIO probe) for which radio it has.

## Power

The car's 12 V through a buck converter to 5 V. A Linux board left on drains the 12 V battery while the car sleeps; the plan is a microcontroller that stays on, watches the bus and switches the board's 5 V (docs/roadmap.md).

## Harness

Nothing is connected to the car yet, and connecting needs the owner's go (AGENTS.md).

The car's CAN port is connector **X179**: 20 cavities, gray on the Model Y since the 2025 refresh, on the right-hand body harness. Tesla's electrical reference gives two pinouts for that car, by build (SOP):

| Cavities (P / N) | SOP7 | SOP10 |
|---|---|---|
| 2 / 3 | Party CAN | Party CAN |
| 4 / 5 | unused | Body CAN |
| 9 / 10 | Vehicle CAN | Vehicle CAN |
| 13 / 14 | Chassis CAN | unused |
| 20 | GND | GND |

Read on 2026-12-21 from service.tesla.com/docs/ModelY/ElectricalReference (prog-217 is SOP7, prog-289 is SOP10), not yet checked against the car.

- **Which build the car is** comes first. Party and Vehicle CAN sit on the same cavities in both, so they are the base.
- **X179 has no 12 V.** Power comes from another connector; which one, and its pinout, is still unknown.
- **One MCP2515 reads one bus.** The image brings up `can0` only; a second bus needs a second controller.
- **No termination.** The car's buses are already terminated: the module's 120 Ω resistor stays out.
- **Measure before plugging anything in**, with the harness in the car and its device end open: power reads 12 to 16 V against chassis, GND near 0 V, each CAN line near 2.5 V (P slightly above, N slightly below). A probe that bridges power and a CAN line can damage a controller.

The harness itself, a T that plugs into X179 without cutting a wire, is still to be chosen.
