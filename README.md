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
- `pocsag_freq`: Override transmission frequency. If specified, this takes priority over `pi_carrier_hz`.
- `pocsag_baud`: Override baud rate (e.g. `512`, `1200`, `2400`). If specified, overrides the default/message baud rate.
- `pocsag_capcode`: Override capcode (pager address). If specified, the bridge will encode outgoing messages using this capcode instead of the message-specific RIC.

