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
