# Bench: three CAN buses over SPI

Can one nRF54L15 keep up with three busy CAN buses, each behind an MCP2518FD on the same SPI? This firmware listens and counts. It never sends: a bus that cannot enter listen-only is not started. **Bench only**; the car is [docs/capture.md](../../docs/capture.md).

Status: it compiles for the board. It has not run on hardware yet.

## Parts

- 1 Seeed XIAO nRF54L15.
- 1 MIKROE MCP2518FD Click (MIKROE-3060), jumpers as shipped: 40 MHz, 3.3 V logic, standby off. Two more only if the first test passes.
- 2 USB-CAN adapters that Linux drives with `gs_usb`: one sends, the other acknowledges. The firmware is listen-only, so it cannot acknowledge.

## Wiring

| Click | XIAO |
|---|---|
| 3.3V, 5V, GND | 3V3, 5V, GND |
| SCK, SDO, SDI | D8, D9, D10 |
| CS | D0 (second board D1, third D2) |
| INT | D3 (second board D4, third D5) |

All CANH together, all CANL together, 120 Ω at the two ends. Unpowered, CANH to CANL must read about 60 Ω.

## Build and flash

Needs an Arm toolchain (here `gcc-arm-none-eabi`), `dtc`, `cmake`, `ninja`, and `west` in a Python venv. Zephyr v4.4.3 is commit `ccb1311ba005f33b66cba15da2a20c74a33feb07`; its manifest pins the modules.

```sh
west init -m https://github.com/zephyrproject-rtos/zephyr --mr v4.4.3 zephyr-ws
cd zephyr-ws && west update --narrow -o=--depth=1 cmsis_6 hal_nordic
test "$(git -C zephyr rev-parse HEAD)" = ccb1311ba005f33b66cba15da2a20c74a33feb07
pip install -r zephyr/scripts/requirements-base.txt
export ZEPHYR_TOOLCHAIN_VARIANT=gnuarmemb GNUARMEMB_TOOLCHAIN_PATH=/usr
west build -b xiao_nrf54l15/nrf54l15/cpuapp ../mando/bench/spi-can
west flash
```

The console is the XIAO's USB serial port, 115200 baud. With one Click fitted, `bus1` and `bus2` report `FAILED`; that is expected.

## Test

1. In `app.overlay` set `can0` to `bitrate = <1000000>`. One full bus at 1 Mbit/s is the load of two full buses at 500 kbit/s.
2. Bring up both adapters: `ip link set canX up type can bitrate 1000000`.
3. Reset the XIAO, then send for a minute from one adapter: `timeout 60 cangen can0 -g 0 -p 10 -L 8`.
4. Compare the `bus0` count with the adapter's TX packets (`ip -s link show can0`).

**Pass:** the counts match, 0 overruns, CPU under 50 %. Then fit the other two Clicks, set 500 kbit/s back, put all three on the same wire and repeat: that is three full buses at once.
**Fail:** the three-chip SPI design does not hold; change it before drawing a board.
