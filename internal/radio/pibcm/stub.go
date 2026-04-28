//go:build !linux || !(arm || arm64)

// Package pibcm implements BCM SoC DMA → GPCLK on linux/arm and linux/arm64 only.
package pibcm
