package radio

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// CLIDisplayOpts controls how much radio detail is appended for console/GTK.
// Verbose mirrors --debug: show unset fields, n/a GPIO/USB paths, and full labels.
type CLIDisplayOpts struct {
	Verbose         bool
	PiAirCarrierHz  int64
	PiAirConfigured bool
	// PocsagBanner is true when the console already shows baud + type on the colored banner line:
	// omit redundant POCSAG summary and use a single compact detail line (no repeated air baud in GPIO text).
	PocsagBanner bool
}

// FormatMessageRadioCLI builds human-readable lines after a message is handled.
// usbSerialBaud is radio.usb_baud (serial port speed); airBaud is POCSAG air rate from metadata for GPIO timing hints.
func FormatMessageRadioCLI(sum PocsagSummary, frameLen int, frameErr error, txSkipped bool, tx TransmitResult, gpioPin int, usbPort string, usbSerialBaud int, opts CLIDisplayOpts) string {
	v := opts.Verbose
	omitDup := opts.PocsagBanner && !v
	if omitDup {
		if s := formatCompactRadioDetails(sum, frameLen, frameErr, txSkipped, tx, gpioPin, usbPort, usbSerialBaud, opts); s != "" {
			return s
		}
		if frameErr != nil && !errors.Is(frameErr, ErrNoPOCSAGPacket) {
			return "  " + fmt.Sprintf("Frame · error: %v", frameErr) + "\n"
		}
		return ""
	}

	var lines []string

	add := func(s string) {
		if strings.TrimSpace(s) != "" {
			lines = append(lines, s)
		}
	}

	// --- POCSAG metadata ---
	switch {
	case !sum.HasPocsagBlock:
		if v {
			add("POCSAG · (no pocsag object in message.metadata)")
		}
	case v:
		tr := sum.Transport
		if tr == "" {
			tr = "(unset)"
		}
		fnName := sum.FunctionName
		if fnName == "" {
			fnName = "-"
		}
		add(fmt.Sprintf("POCSAG · transport=%s · RIC %07d · %d baud · function %d (%s) · packet %d B · base64 len %d",
			tr, sum.RIC, sum.Baud, sum.Function, fnName, sum.PacketBytes, sum.PacketBase64Len))
	default:
		parts := []string{fmt.Sprintf("RIC %07d", sum.RIC)}
		if sum.Baud > 0 {
			parts = append(parts, fmt.Sprintf("%d baud", sum.Baud))
		}
		if fn := strings.TrimSpace(sum.FunctionName); fn != "" {
			parts = append(parts, fn)
		} else {
			parts = append(parts, fmt.Sprintf("fn %d", sum.Function))
		}
		add("POCSAG · " + strings.Join(parts, " · "))
	}

	// --- Frame ---
	switch {
	case frameErr == nil && frameLen > 0:
		if v {
			add(fmt.Sprintf("Frame · decoded %d-byte POCSAG payload (packet_base64)", frameLen))
		} else {
			add(fmt.Sprintf("Frame · %d bytes", frameLen))
		}
	case frameErr != nil && errors.Is(frameErr, ErrNoPOCSAGPacket):
		if v {
			add(fmt.Sprintf("Frame · none (%v)", frameErr))
		} else if sum.HasPocsagBlock {
			add("Frame · no packet_base64")
		}
	case frameErr != nil:
		add(fmt.Sprintf("Frame · error: %v", frameErr))
	default:
		if v {
			add("Frame · none")
		}
	}

	// --- Transmit ---
	if txSkipped {
		if v {
			add("Transmit · skipped (no payload to GPIO or USB)")
		} else if sum.HasPocsagBlock || len(lines) > 0 {
			add("Transmit · skipped (no decoded frame)")
		}
	} else {
		gpioShow := v || !errors.Is(tx.GPIO4Err, ErrGPIOUnsupported)
		usbShow := v || strings.TrimSpace(usbPort) != "" ||
			(tx.USBErr != nil && !errors.Is(tx.USBErr, ErrUSBNotConfigured))

		airBaud := clampPocsagBaud(sum.Baud)
		if gpioShow {
			if v {
				add(fmt.Sprintf("Transmit · GPIO pin %d · %s", gpioPin, formatGPIOTXLine(tx.GPIO4Err, frameLen, airBaud, false)))
			} else {
				add(fmt.Sprintf("Transmit · GPIO pin %d · %s", gpioPin, formatGPIOTXShort(tx.GPIO4Err, frameLen, airBaud, false)))
			}
		}
		if usbShow {
			if v {
				add(fmt.Sprintf("Transmit · USB %s · %s", usbSerialLabel(usbPort), formatUSBTXLine(tx.USBErr, frameLen, usbSerialBaud)))
			} else {
				add(fmt.Sprintf("Transmit · USB %s · %s", usbPortShort(usbPort), formatUSBTXShort(tx.USBErr, frameLen, usbSerialBaud)))
			}
		}
		if tx.PiAirUsed {
			if v {
				add(fmt.Sprintf("Transmit · Pi DMA · %s", formatPiAirTXLine(tx.PiAirErr, opts.PiAirCarrierHz, true)))
			} else {
				add(fmt.Sprintf("Transmit · Pi DMA · %s", formatPiAirTXShort(tx.PiAirErr, opts.PiAirCarrierHz)))
			}
		}
		if !gpioShow && !usbShow && !opts.PiAirConfigured {
			add("Transmit · no interface configured (set radio.usb_port, GPIO on Linux, or radio.pi_dma_pocsag)")
		}
		// Explicit RF outcome when we showed at least one TX line but nothing succeeded (avoid duplicating
		// "no interface configured" when both GPIO and USB rows are hidden).
		if !airTransmitOK(tx) && (gpioShow || usbShow || tx.PiAirUsed) {
			add("Air · not transmitted (no RF path reported success — USB, GPIO, or Pi DMA)")
		}
	}

	if len(lines) == 0 {
		return ""
	}
	out := strings.Builder{}
	for i, ln := range lines {
		if i > 0 {
			out.WriteByte('\n')
		}
		out.WriteString("  ")
		out.WriteString(ln)
	}
	out.WriteByte('\n')
	return out.String()
}

// formatCompactRadioDetails is one line after the message when the POCSAG banner already shows baud + type.
func formatCompactRadioDetails(sum PocsagSummary, frameLen int, frameErr error, txSkipped bool, tx TransmitResult, gpioPin int, usbPort string, usbSerialBaud int, opts CLIDisplayOpts) string {
	airBaud := clampPocsagBaud(sum.Baud)
	omitAirBaud := true
	var parts []string

	switch {
	case frameErr != nil && errors.Is(frameErr, ErrNoPOCSAGPacket) && sum.HasPocsagBlock:
		parts = append(parts, "no packet")
	case frameErr != nil:
		return ""
	case frameLen > 0:
		parts = append(parts, fmt.Sprintf("%dB", frameLen))
	default:
		return ""
	}

	if txSkipped {
		parts = append(parts, "TX skipped")
		return "  " + strings.Join(parts, " · ") + "\n"
	}

	gpioShow := !errors.Is(tx.GPIO4Err, ErrGPIOUnsupported)
	usbShow := strings.TrimSpace(usbPort) != "" || (tx.USBErr != nil && !errors.Is(tx.USBErr, ErrUSBNotConfigured))

	if gpioShow {
		parts = append(parts, fmt.Sprintf("GPIO%d %s", gpioPin, formatGPIOTXShort(tx.GPIO4Err, frameLen, airBaud, omitAirBaud)))
	}
	if usbShow {
		parts = append(parts, fmt.Sprintf("USB %s", formatUSBTXShort(tx.USBErr, frameLen, usbSerialBaud)))
	}
	if tx.PiAirUsed {
		parts = append(parts, "PiDMA "+formatPiAirTXShort(tx.PiAirErr, opts.PiAirCarrierHz))
	}
	if !airTransmitOK(tx) && (gpioShow || usbShow || tx.PiAirUsed) {
		parts = append(parts, "Air: none ok")
	}

	if len(parts) == 0 {
		return ""
	}
	return "  " + strings.Join(parts, " · ") + "\n"
}

// airTransmitOK is true if at least one transmitter wrote bytes (nil error = success for that path).
func airTransmitOK(tx TransmitResult) bool {
	if tx.GPIO4Err == nil || tx.USBErr == nil {
		return true
	}
	return tx.PiAirUsed && tx.PiAirErr == nil
}

func formatGPIOTXLine(err error, frameLen, airBaud int, omitAirBaud bool) string {
	if err == nil {
		return gpioOKDetail(frameLen, airBaud, true, omitAirBaud)
	}
	if errors.Is(err, ErrGPIOUnsupported) {
		return "n/a (GPIO not available on this OS)"
	}
	if errors.Is(err, ErrGPIOSysfsNotAvailable) {
		return "n/a (legacy /sys/class/gpio removed on this kernel — use radio.usb_port or gpiochip tooling)"
	}
	if errors.Is(err, ErrGPIOPacketLength) {
		return "FAIL: frame must be multiple of 4 bytes (codewords)"
	}
	if errors.Is(err, ErrGPIOSkippedPiDMA) {
		return "n/a (GPIO NRZ skipped — Pi DMA POCSAG)"
	}
	return "FAIL: " + err.Error()
}

func formatGPIOTXShort(err error, frameLen, airBaud int, omitAirBaud bool) string {
	if err == nil {
		return gpioOKDetail(frameLen, airBaud, false, omitAirBaud)
	}
	if errors.Is(err, ErrGPIOUnsupported) {
		return "n/a"
	}
	if errors.Is(err, ErrGPIOSysfsNotAvailable) {
		return "n/a (no sysfs GPIO)"
	}
	if errors.Is(err, ErrGPIOPacketLength) {
		return "FAIL: bad frame length"
	}
	if errors.Is(err, ErrGPIOSkippedPiDMA) {
		return "n/a (Pi DMA)"
	}
	return "FAIL: " + err.Error()
}

func formatPiAirTXLine(err error, carrierHz int64, verbose bool) string {
	if err == nil {
		if verbose && carrierHz > 0 {
			return fmt.Sprintf("ok - DMA→GPCLK FSK @ carrier %d Hz", carrierHz)
		}
		return "ok - DMA→GPCLK FSK"
	}
	return "FAIL: " + err.Error()
}

func formatPiAirTXShort(err error, carrierHz int64) string {
	if err == nil {
		if carrierHz > 0 {
			return fmt.Sprintf("ok @ %d Hz", carrierHz)
		}
		return "ok"
	}
	return "FAIL: " + err.Error()
}

func formatUSBTXLine(err error, frameLen, serialBaud int) string {
	if err == nil {
		return usbOKDetail(frameLen, serialBaud, true)
	}
	if errors.Is(err, ErrUSBNotConfigured) {
		return "n/a (usb_port empty — set radio.usb_port to enable)"
	}
	return "FAIL: " + err.Error()
}

func formatUSBTXShort(err error, frameLen, serialBaud int) string {
	if err == nil {
		return usbOKDetail(frameLen, serialBaud, false)
	}
	if errors.Is(err, ErrUSBNotConfigured) {
		return "n/a"
	}
	return "FAIL: " + err.Error()
}

func usbSerialLabel(port string) string {
	p := strings.TrimSpace(port)
	if p == "" {
		return "(not configured)"
	}
	return fmt.Sprintf("%q @ usb_baud from config", p)
}

func usbPortShort(port string) string {
	p := strings.TrimSpace(port)
	if p == "" {
		return "(not set)"
	}
	return p
}

func gpioOKDetail(frameLen, airBaud int, verbose, omitAirBaud bool) string {
	if frameLen <= 0 || airBaud <= 0 {
		return "ok (GPIO finished; no frame stats)"
	}
	bits := frameLen * 8
	d := time.Duration(float64(time.Second) * float64(bits) / float64(airBaud))
	sec := d.Seconds()
	if verbose {
		if omitAirBaud {
			return fmt.Sprintf("ok - NRZ: %d bits (~%.2fs on pin; syscall path returned success)", bits, sec)
		}
		return fmt.Sprintf("ok - NRZ: %d bits @ %d baud POCSAG (~%.2fs on pin; syscall path returned success)", bits, airBaud, sec)
	}
	if omitAirBaud {
		return fmt.Sprintf("ok ~%.1fs NRZ", sec)
	}
	return fmt.Sprintf("ok - %d bits @ %d baud (~%.1fs NRZ)", bits, airBaud, sec)
}

func usbOKDetail(frameLen, serialBaud int, verbose bool) string {
	if frameLen <= 0 {
		return "ok (serial write returned; no byte count)"
	}
	sb := serialBaud
	if sb <= 0 {
		sb = 9600
	}
	if verbose {
		return fmt.Sprintf("ok - wrote %d B raw frame to serial @ %d baud (modem must accept this payload)", frameLen, sb)
	}
	return fmt.Sprintf("ok - %d B @ serial %d baud", frameLen, sb)
}
