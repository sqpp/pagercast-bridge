//go:build linux && (arm || arm64)

package pibcm

import (
	"fmt"
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/unix"
)

// PeripheralBase returns the ARM physical base for SoC registers (Pi3/4 style).
func PeripheralBase() (uint64, error) {
	model, err := os.ReadFile("/proc/device-tree/model")
	if err != nil {
		return 0, fmt.Errorf("pibcm: read device-tree model: %w", err)
	}
	m := strings.ToLower(string(model))
	if strings.Contains(m, "raspberry pi 5") {
		return 0, fmt.Errorf("pibcm: Raspberry Pi 5 (RP1) is not supported by this DMA path yet")
	}
	if strings.Contains(m, "raspberry pi 4") || strings.Contains(m, "raspberry pi 400") ||
		strings.Contains(m, "compute module 4") {
		return 0xFE000000, nil
	}
	if strings.Contains(m, "raspberry pi") {
		return 0x3F000000, nil
	}
	return 0, fmt.Errorf("pibcm: not a recognized Raspberry Pi (%q)", strings.TrimSpace(string(model)))
}

// MapPeripheralRange mmaps [base+byteOff, base+byteOff+length) and returns a uint32 register view.
// Caller must unix.Munmap(raw) before closing f.
func MapPeripheralRange(base uint64, byteOff, length int) (regs []uint32, raw []byte, f *os.File, err error) {
	pa := int64(base) + int64(byteOff)
	pageOff := pa % int64(pageSize)
	mapPa := pa - pageOff
	mapLen := int(pageOff) + length
	pages := (mapLen + pageSize - 1) / pageSize
	mapLenBytes := pages * pageSize

	f, err = os.OpenFile("/dev/mem", os.O_RDWR|unix.O_SYNC, 0)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("pibcm: /dev/mem: %w", err)
	}
	b, err := unix.Mmap(int(f.Fd()), mapPa, mapLenBytes, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		f.Close()
		return nil, nil, nil, fmt.Errorf("pibcm: mmap: %w", err)
	}
	nWords := (length + 3) / 4
	reg := unsafe.Slice((*uint32)(unsafe.Pointer(&b[pageOff])), nWords)
	return reg, b, f, nil
}
