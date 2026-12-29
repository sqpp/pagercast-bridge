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

### Pi DMA notes

At startup the app logs the configured carrier, effective GPCLK divider, live PLLD, and DMA channel. If the historical GPCLK divisor clamp applies (div forced into `[2,4095]`), a **warning** is logged with the requested carrier, PLLD, and effective div — transmit behaviour is unchanged.

SIGINT/SIGTERM cancel in-flight DMA and restore PLLD_FRAC, GPCLK0, PWM clocks, and GPIO4 mode.

Optionally set `pi_dma_channel` explicitly and free that channel from the kernel if needed (see Raspberry Pi OS `config.txt` / `dtoverlay` docs). Run as root (or with access to `/dev/mem` and `/dev/vcio`).

