# PagerBridge

PagerBridge is a Go client application that connects to PagerCast carrier edges via Socket.IO-style contracts, authenticates sessions, monitors edge health, receives messages, and transmits payloads through GPIO4 and USB radios.

## Build

```bash
cd pagerbridge
go test ./...
go run ./cmd/pagerbridge
```

## GTK4 UI

Run with GTK build tag:

```bash
cd pagerbridge
go run -tags gtk ./cmd/pagerbridge
```

If GTK4 development libraries are missing on Linux:

```bash
sudo apt install libgtk-4-dev libadwaita-1-dev libgirepository1.0-dev pkg-config
```

## Linux config

Default config path:

`~/.config/pagerbridge/config.json`

See [config.json.example](config.json.example) in the root directory for a template.

### Radio Settings
- `pi_dma_pocsag`: Enables the Raspberry Pi DMA transmitter.
- `pi_carrier_hz`: Default center frequency (in Hz) used for transmitting POCSAG.
- `pocsag_freq`: Override transmission frequency. If specified, this takes priority over `pi_carrier_hz`. Values below `1e6` are treated as MHz (e.g. `169.65`).
- `pi_deviation_hz`: FSK peak deviation in Hz (`0` → driver default ~4500).
- `pi_dma_channel`: BCM DMA channel (`0` → platform default: **7** on Pi 4 / 400 / CM4, **14** on earlier Pis). Prefer a channel outside the kernel `dmaengine` pool if you see TX glitches or system instability.
- `pocsag_baud`: Override baud rate (e.g. `512`, `1200`, `2400`). If specified, overrides the default/message baud rate.
- `pocsag_capcode`: Override capcode (pager address). If specified, the bridge will encode outgoing messages using this capcode instead of the message-specific RIC.

### Pi DMA carrier limits

GPCLK0 is sourced from PLLD with an integer divisor of at least **2**, so the maximum carrier is about **PLLD/2** (typically ~375 MHz when PLLD PER is ~750 MHz). Frequencies above that (for example `462.825` MHz) are **rejected with a clear error** instead of silently clamping the divisor. At startup the app logs the effective carrier, GPCLK divider, live PLLD, and DMA channel.

SIGINT/SIGTERM cancel in-flight DMA and restore PLLD_FRAC, GPCLK0, PWM clocks, and GPIO4 mode.

#### Suggested Pi config changes

1. Set `pocsag_freq` / `pi_carrier_hz` to a legal value ≤ PLLD/2 for your board (VHF examples like `169.65` / `169650000` are in range).
2. Optionally set `pi_dma_channel` explicitly (e.g. `14`) and free that channel from the kernel if needed, for example via `/boot/firmware/config.txt` / `dtoverlay` guidance for your Raspberry Pi OS version.
3. Run as root (or with access to `/dev/mem` and `/dev/vcio`).

