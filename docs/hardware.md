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

Model Y Juniper: the diagnostic connector is behind the center console (Enhauto's install guides show where). The harness is still to be chosen; until then, nothing is connected to the car.
