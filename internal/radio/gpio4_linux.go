package radio

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/warthog618/go-gpiocdev"
)

// defaultGPIOChip is the Linux gpiochip device name (under /dev/) used when
// legacy sysfs is absent. Pi 0–4: gpiochip0; Pi 5 may use gpiochip4 on some kernels.
const defaultGPIOChip = "gpiochip0"

func (g GPIO4Transmitter) Transmit(ctx context.Context, payload []byte, pocsagBaud int) error {
	if g.SkipNRZ {
		return ErrGPIOSkippedPiDMA
	}
	if g.Pin == 0 {
		g.Pin = 4
	}
	baud := clampPocsagBaud(pocsagBaud)
	const exportPath = "/sys/class/gpio/export"
	if _, err := os.Stat(exportPath); err == nil {
		return transmitSysfsPocsag(ctx, g.Pin, payload, baud)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("gpio sysfs: %w", err)
	}
	return transmitGpiochipPocsag(ctx, defaultGPIOChip, g.Pin, payload, baud)
}

func transmitSysfsPocsag(ctx context.Context, pin int, payload []byte, baud int) error {
	const exportPath = "/sys/class/gpio/export"
	base := fmt.Sprintf("/sys/class/gpio/gpio%d", pin)
	if _, err := os.Stat(base); err != nil {
		if err := os.WriteFile(exportPath, []byte(fmt.Sprintf("%d", pin)), 0o644); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return ErrGPIOSysfsNotAvailable
			}
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(base, "direction"), []byte("out"), 0o644); err != nil {
		return err
	}
	valuePath := filepath.Join(base, "value")
	bitPeriod := time.Second / time.Duration(baud)
	next := time.Now()
	return forEachPocsagGPIOBit(payload, func(bit int) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		s := "0"
		if bit != 0 {
			s = "1"
		}
		if err := os.WriteFile(valuePath, []byte(s), 0o644); err != nil {
			return err
		}
		next = next.Add(bitPeriod)
		if d := time.Until(next); d > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(d):
			}
		}
		return nil
	})
}

func transmitGpiochipPocsag(ctx context.Context, chip string, pin int, payload []byte, baud int) error {
	line, err := gpiocdev.RequestLine(chip, pin, gpiocdev.AsOutput(0), gpiocdev.WithConsumer("pagerbridge"))
	if err != nil {
		return fmt.Errorf("gpiochip %s line %d: %w", chip, pin, err)
	}
	defer func() {
		_ = line.Reconfigure(gpiocdev.AsInput)
		_ = line.Close()
	}()

	bitPeriod := time.Second / time.Duration(baud)
	next := time.Now()
	return forEachPocsagGPIOBit(payload, func(bit int) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err := line.SetValue(bit); err != nil {
			return err
		}
		next = next.Add(bitPeriod)
		if d := time.Until(next); d > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(d):
			}
		}
		return nil
	})
}
