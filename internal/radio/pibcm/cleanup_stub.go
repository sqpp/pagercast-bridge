//go:build !linux || !(arm || arm64)

package pibcm

// ForceCloseLive is a no-op on platforms without the BCM DMA path.
func ForceCloseLive() {}

// AtExitCloseLive is a no-op on platforms without the BCM DMA path.
func AtExitCloseLive() {}
