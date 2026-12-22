/* Bench test: can one nRF54L15 keep up with three busy CAN buses over SPI?
 * Listen-only. Prints, every second, the frames received per bus since start,
 * the receive overruns (each one means lost frames) and the CPU load.
 */
#include <zephyr/drivers/can.h>
#include <zephyr/kernel.h>
#include <zephyr/sys/atomic.h>

static const struct device *const bus[] = {
	DEVICE_DT_GET(DT_NODELABEL(can0)),
	DEVICE_DT_GET(DT_NODELABEL(can1)),
	DEVICE_DT_GET(DT_NODELABEL(can2)),
};

static atomic_t frames[ARRAY_SIZE(bus)];

static void on_frame(const struct device *dev, struct can_frame *frame, void *count)
{
	atomic_inc(count);
}

/* Listen-only is the safety property: a bus that cannot enter it is never started. */
static int start(int i)
{
	const struct can_filter std = {0};
	const struct can_filter ext = {.flags = CAN_FILTER_IDE};
	int err;

	if (!device_is_ready(bus[i])) {
		return -ENODEV;
	}
	err = can_set_mode(bus[i], CAN_MODE_LISTENONLY);
	if (err) {
		return err;
	}
	err = can_add_rx_filter(bus[i], on_frame, &frames[i], &std);
	if (err < 0) {
		return err;
	}
	err = can_add_rx_filter(bus[i], on_frame, &frames[i], &ext);
	if (err < 0) {
		return err;
	}
	return can_start(bus[i]);
}

int main(void)
{
	k_thread_runtime_stats_t now, last = {0};

	for (int i = 0; i < ARRAY_SIZE(bus); i++) {
		int err = start(i);

		printk("bus%d: %s (%d)\n", i, err ? "FAILED" : "listening", err);
	}

	while (1) {
		k_sleep(K_SECONDS(1));
		k_thread_runtime_stats_all_get(&now);
		for (int i = 0; i < ARRAY_SIZE(bus); i++) {
			printk("bus%d %ld frames %u overruns | ", i, atomic_get(&frames[i]),
			       can_stats_get_rx_overruns(bus[i]));
		}
		printk("cpu %u%%\n", (uint32_t)(100 * (now.total_cycles - last.total_cycles) /
						(now.execution_cycles - last.execution_cycles)));
		last = now;
	}
}
