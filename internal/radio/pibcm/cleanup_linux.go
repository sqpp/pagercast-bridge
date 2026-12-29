//go:build linux && (arm || arm64)

package pibcm

import (
	"os"
	"os/signal"
	"sync"
	"syscall"
)

var (
	liveMu       sync.Mutex
	liveSession  *FMSession
	signalOnce   sync.Once
	shutdownOnce sync.Once
)

// registerLiveSession records s so SIGINT/SIGTERM can restore clocks/GPIO if the
// process is interrupted mid-transmit. Close unregisters.
func registerLiveSession(s *FMSession) {
	if s == nil {
		return
	}
	installSignalCleanup()
	liveMu.Lock()
	liveSession = s
	liveMu.Unlock()
}

func unregisterLiveSession(s *FMSession) {
	liveMu.Lock()
	if liveSession == s {
		liveSession = nil
	}
	liveMu.Unlock()
}

func installSignalCleanup() {
	signalOnce.Do(func() {
		ch := make(chan os.Signal, 2)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		go func() {
			for range ch {
				ForceCloseLive()
			}
		}()
	})
}

// ForceCloseLive best-effort stops DMA and restores PLLD/GPCLK/PWM/GPIO4 for any
// open FMSession. Safe to call multiple times and from signal handlers / process exit.
func ForceCloseLive() {
	liveMu.Lock()
	s := liveSession
	liveSession = nil
	liveMu.Unlock()
	if s != nil {
		_ = s.Close()
	}
}

// AtExitCloseLive registers a process-exit hook that restores hardware state.
// Call once from main when the Pi DMA path may be used.
func AtExitCloseLive() {
	shutdownOnce.Do(func() {
		installSignalCleanup()
	})
}
