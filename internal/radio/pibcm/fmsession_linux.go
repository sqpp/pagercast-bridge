//go:build linux && (arm || arm64)

package pibcm

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

const cbBytes = 32

var xoscHz int64 = 19_200_000

func init() {
	if base, err := PeripheralBase(); err == nil && base == 0xFE000000 {
		xoscHz = 54_000_000
	}
}

// readPLLDPeriphHz returns the PLLD peripheral output frequency (Hz) from CM/PLL registers,
// matching librpitx clkgpio::GetPllFrequency(clk_plld).
func readPLLDPeriphHz(clk []uint32) int64 {
	xosc := uint64(xoscHz)
	if len(clk) <= IdxPLLD_PER {
		return 750_000_000
	}
	ctrl := clk[IdxPLLD_CTRL]
	per := uint64(clk[IdxPLLD_PER])
	frac := uint64(clk[IdxPLLD_FRAC]) & 0xffffff
	pdiv := uint64((ctrl >> 12) & 7)
	if pdiv == 0 {
		pdiv = 1
	}
	ndiv := uint64(ctrl & 0x3ff)
	if ndiv == 0 || per == 0 {
		return 750_000_000
	}
	vco := xosc*ndiv + (xosc*frac)/(1<<20)
	denom := uint64((2 * per) >> 1)
	if denom == 0 {
		return 750_000_000
	}
	return int64(vco / denom / pdiv)
}

func waitCMNotBusy(clk []uint32, idx int) {
	deadline := time.Now().Add(50 * time.Millisecond)
	for time.Now().Before(deadline) {
		if clk[idx]&CMCTLBusy == 0 {
			return
		}
		time.Sleep(5 * time.Microsecond)
	}
}

// setupPWMClock programs CM_PWM from PLLD (ngfmdmasync pattern) so the PWM serializer drains the FIFO at
// approximately paceHz steps per second (librpitx pwmgpio::SetPllNumber(clk_plld,1); SetFrequency).
func setupPWMClock(clk []uint32, paceHz int) error {
	if len(clk) <= IdxCMPWMDIV {
		return fmt.Errorf("pibcm: clk register view too small")
	}
	const pwmPrediv = 32
	pllHz := readPLLDPeriphHz(clk)
	mashBits := uint32(1 << 9)
	src := uint32(CMSrcPLLD & 0xF)

	r := float64(pllHz) / (float64(paceHz) * float64(pwmPrediv))
	div := uint32(r)
	frac := uint32(4096 * (r - float64(div)))
	if div < 2 {
		div = 2
	}
	if div > 4095 {
		div = 4095
		frac = 0
	}
	clk[IdxCMPWMCTL] = CMPasswd | mashBits | src | (0 << 4)
	waitCMNotBusy(clk, IdxCMPWMCTL)
	time.Sleep(150 * time.Microsecond)
	clk[IdxCMPWMDIV] = CMPasswd | ((div & 0xfff) << 12) | (frac & 0xfff)
	waitCMNotBusy(clk, IdxCMPWMCTL)
	time.Sleep(150 * time.Microsecond)
	clk[IdxCMPWMCTL] = CMPasswd | mashBits | src | (1 << 4)
	waitCMNotBusy(clk, IdxCMPWMCTL)
	time.Sleep(150 * time.Microsecond)
	return nil
}

// restorePWMClock best-effort restores CM_PWMCTL/DIV captured at session open.
func restorePWMClock(clk []uint32, savedCTL, savedDIV uint32) error {
	if clk == nil || len(clk) <= IdxCMPWMDIV {
		return nil
	}
	kill := (savedCTL &^ uint32(1<<4)) | CMPasswd
	clk[IdxCMPWMCTL] = kill
	waitCMNotBusy(clk, IdxCMPWMCTL)
	time.Sleep(150 * time.Microsecond)
	clk[IdxCMPWMDIV] = (savedDIV & 0x00FFFFFF) | CMPasswd
	waitCMNotBusy(clk, IdxCMPWMCTL)
	time.Sleep(150 * time.Microsecond)
	clk[IdxCMPWMCTL] = (savedCTL & 0x00FFFFFF) | CMPasswd
	waitCMNotBusy(clk, IdxCMPWMCTL)
	time.Sleep(150 * time.Microsecond)
	return nil
}

// setupGP0Clock programs CM_GP0CTL from PLLD (fmdmasync pattern) so GPCLK0 runs at carrierHz initially.
func setupGP0Clock(clk []uint32, carrierHz int64) error {
	if len(clk) <= IdxGPCLK0Div {
		return fmt.Errorf("pibcm: clk register view too small")
	}
	pllHz := readPLLDPeriphHz(clk)
	d, err := ComputeGPCLKDivider(pllHz, carrierHz)
	if err != nil {
		return err
	}
	mashBits := uint32(1 << 9) // MASH = 1
	src := uint32(CMSrcPLLD & 0xF)

	clk[IdxGPCLK0Ctl] = CMPasswd | (0 << 4) // stop clock
	waitCMNotBusy(clk, IdxGPCLK0Ctl)
	time.Sleep(150 * time.Microsecond)

	clk[IdxGPCLK0Div] = CMPasswd | ((d.Div & 0xfff) << 12) | (d.Frac & 0xfff)
	time.Sleep(150 * time.Microsecond)

	clk[IdxGPCLK0Ctl] = CMPasswd | mashBits | src | (1 << 4) // start clock
	waitCMNotBusy(clk, IdxGPCLK0Ctl)
	time.Sleep(150 * time.Microsecond)
	return nil
}

// restorePLLDFrac best-effort restores PLLD_FRAC captured at session open (DMA modulates it).
func restorePLLDFrac(clk []uint32, saved uint32) {
	if clk == nil || len(clk) <= IdxPLLD_FRAC {
		return
	}
	clk[IdxPLLD_FRAC] = (saved & 0x00FFFFFF) | CMPasswd
}

// restoreGP0Clock best-effort restores CM_GP0CTL/DIV captured at session open.
func restoreGP0Clock(clk []uint32, savedCTL, savedDIV uint32) error {
	if clk == nil || len(clk) <= IdxGPCLK0Div {
		return nil
	}
	kill := (savedCTL &^ uint32(1<<4)) | CMPasswd
	clk[IdxGPCLK0Ctl] = kill
	waitCMNotBusy(clk, IdxGPCLK0Ctl)
	time.Sleep(150 * time.Microsecond)
	clk[IdxGPCLK0Div] = (savedDIV & 0x00FFFFFF) | CMPasswd
	waitCMNotBusy(clk, IdxGPCLK0Ctl)
	time.Sleep(150 * time.Microsecond)
	clk[IdxGPCLK0Ctl] = (savedCTL & 0x00FFFFFF) | CMPasswd
	waitCMNotBusy(clk, IdxGPCLK0Ctl)
	time.Sleep(150 * time.Microsecond)
	return nil
}

// FMSession streams GPCLK divisor samples via DMA, paced by PWM DREQ (librpitx fmdmasync pattern).
type FMSession struct {
	mb     *Mailbox
	handle uint32
	bus    uint32
	blob   []byte
	memf   *os.File

	dmaRegs []uint32
	dmaRaw  []byte
	dmaf    *os.File

	pwmRegs []uint32
	pwmRaw  []byte
	pwmf    *os.File

	genRegs      []uint32
	genRaw       []byte
	genf         *os.File
	savedGPFSEL0 uint32

	clkRegs                  []uint32
	clkRaw                   []byte
	clkf                     *os.File
	savedPWMCTL, savedPWMDIV uint32
	pwmClockTouched          bool
	savedGP0CTL, savedGP0DIV uint32
	gp0ClockTouched          bool
	savedPLLDFrac            uint32
	plldTouched              bool

	dmaCh   int
	fifoLen int
	cbMem   int

	closeMu sync.Mutex
	closed  bool
}

// OpenFMSession allocates a linear CB chain for fifoLen frequency samples (each sample = GPCLK write + PWM wait).
// paceHz is the DMA sample rate in Hz (e.g. POCSAG baud × samples-per-bit); it configures the PWM reference clock
// so the PWM FIFO drains and DMA DREQ pacing matches the intended symbol timing (librpitx pwmgpio::SetFrequency).
// dmaChannel selects the BCM DMA engine channel; 0 uses DefaultDMAChannel for the SoC.
func OpenFMSession(fifoLen, paceHz int, carrierHz int64, dmaChannel int) (*FMSession, error) {
	if fifoLen < 32 || fifoLen > MaxFMDMASamples {
		return nil, fmt.Errorf("pibcm: fifoLen %d out of range [32,%d]", fifoLen, MaxFMDMASamples)
	}
	if paceHz < 200 || paceHz > 50_000_000 {
		return nil, fmt.Errorf("pibcm: paceHz %d out of range [200,50000000]", paceHz)
	}
	base, err := PeripheralBase()
	if err != nil {
		return nil, err
	}
	dmaCh := dmaChannel
	if dmaCh == 0 {
		dmaCh = DefaultDMAChannel(base)
	}
	if err := ValidateDMAChannel(dmaCh); err != nil {
		return nil, err
	}

	mb, err := OpenMailbox()
	if err != nil {
		return nil, err
	}

	flags := uint32(MemFlagAllocUncachedPi3)
	if base == 0xFE000000 {
		flags = MemFlagAllocUncachedPi4
	}

	numCB := fifoLen * 2
	cbMem := ((numCB * cbBytes) + 255) &^ 255
	userWords := fifoLen
	total := cbMem + userWords*4
	pages := (total + pageSize - 1) / pageSize
	allocSize := uint32(pages * pageSize)

	h, err := mb.MemAlloc(allocSize, pageSize, flags)
	if err != nil {
		_ = mb.Close()
		return nil, err
	}
	bus, err := mb.MemLock(h)
	if err != nil {
		_ = mb.MemFree(h)
		_ = mb.Close()
		return nil, err
	}
	blob, memf, err := MmapGPU(bus, int(allocSize))
	if err != nil {
		_ = mb.MemUnlock(h)
		_ = mb.MemFree(h)
		_ = mb.Close()
		return nil, err
	}
	if need := cbMem + userWords*4; len(blob) < need {
		_ = unix.Munmap(blob)
		_ = memf.Close()
		_ = mb.MemUnlock(h)
		_ = mb.MemFree(h)
		_ = mb.Close()
		return nil, fmt.Errorf("pibcm: mapped blob %d B < layout %d B", len(blob), need)
	}

	dmaRegs, dmaRaw, dmaf, err := MapPeripheralRange(base, OffDMA, OffDMALen)
	if err != nil {
		_ = unix.Munmap(blob)
		_ = memf.Close()
		_ = mb.MemUnlock(h)
		_ = mb.MemFree(h)
		_ = mb.Close()
		return nil, err
	}

	clkRegs, clkRaw, clkf, err := MapPeripheralRange(base, OffCLK, OffCLKLen)
	if err != nil {
		_ = unix.Munmap(dmaRaw)
		_ = dmaf.Close()
		_ = unix.Munmap(blob)
		_ = memf.Close()
		_ = mb.MemUnlock(h)
		_ = mb.MemFree(h)
		_ = mb.Close()
		return nil, err
	}

	pwmRegs, pwmRaw, pwmf, err := MapPeripheralRange(base, OffPWM, OffPWMLen)
	if err != nil {
		_ = unix.Munmap(clkRaw)
		_ = clkf.Close()
		_ = unix.Munmap(dmaRaw)
		_ = dmaf.Close()
		_ = unix.Munmap(blob)
		_ = memf.Close()
		_ = mb.MemUnlock(h)
		_ = mb.MemFree(h)
		_ = mb.Close()
		return nil, err
	}

	savedCTL := clkRegs[IdxCMPWMCTL]
	savedDIV := clkRegs[IdxCMPWMDIV]
	savedGP0CTL := clkRegs[IdxGPCLK0Ctl]
	savedGP0DIV := clkRegs[IdxGPCLK0Div]
	savedPLLDFrac := clkRegs[IdxPLLD_FRAC]

	// Reject out-of-range carriers before touching clocks (no silent div clamp).
	if _, err := ComputeGPCLKDivider(readPLLDPeriphHz(clkRegs), carrierHz); err != nil {
		_ = unix.Munmap(pwmRaw)
		_ = pwmf.Close()
		_ = unix.Munmap(clkRaw)
		_ = clkf.Close()
		_ = unix.Munmap(dmaRaw)
		_ = dmaf.Close()
		_ = unix.Munmap(blob)
		_ = memf.Close()
		_ = mb.MemUnlock(h)
		_ = mb.MemFree(h)
		_ = mb.Close()
		return nil, err
	}

	if err := setupPWMClock(clkRegs, paceHz); err != nil {
		_ = unix.Munmap(pwmRaw)
		_ = pwmf.Close()
		_ = unix.Munmap(clkRaw)
		_ = clkf.Close()
		_ = unix.Munmap(dmaRaw)
		_ = dmaf.Close()
		_ = unix.Munmap(blob)
		_ = memf.Close()
		_ = mb.MemUnlock(h)
		_ = mb.MemFree(h)
		_ = mb.Close()
		return nil, err
	}

	if err := setupGP0Clock(clkRegs, carrierHz); err != nil {
		_ = restorePWMClock(clkRegs, savedCTL, savedDIV)
		_ = unix.Munmap(pwmRaw)
		_ = pwmf.Close()
		_ = unix.Munmap(clkRaw)
		_ = clkf.Close()
		_ = unix.Munmap(dmaRaw)
		_ = dmaf.Close()
		_ = unix.Munmap(blob)
		_ = memf.Close()
		_ = mb.MemUnlock(h)
		_ = mb.MemFree(h)
		_ = mb.Close()
		return nil, err
	}

	// Minimal PWM1 FIFO mode so DMA PWM DREQ paces GPCLK writes (librpitx pattern).
	const pwmPrediv = 32
	pwmRegs[IdxPWMRNG1] = pwmPrediv
	pwmRegs[IdxPWMRNG2] = pwmPrediv
	pwmRegs[IdxPWMDMAC] = PWMDMACENAB | PWMDMACTHRSH
	pwmRegs[IdxPWMCTL] = PWMCTLCLRF | PWMCTLUSEF1 | PWMCTLRPTL1 | PWMCTLMODE1 | PWMCTLPWEN1

	genRegs, genRaw, genf, err := MapPeripheralRange(base, OffGeneral, int(OffGenLen))
	if err != nil {
		_ = restoreGP0Clock(clkRegs, savedGP0CTL, savedGP0DIV)
		_ = restorePWMClock(clkRegs, savedCTL, savedDIV)
		_ = unix.Munmap(pwmRaw)
		_ = pwmf.Close()
		_ = unix.Munmap(clkRaw)
		_ = clkf.Close()
		_ = unix.Munmap(dmaRaw)
		_ = dmaf.Close()
		_ = unix.Munmap(blob)
		_ = memf.Close()
		_ = mb.MemUnlock(h)
		_ = mb.MemFree(h)
		_ = mb.Close()
		return nil, err
	}
	const gpclkPin = 4
	origGPFSEL0 := genRegs[0]
	shift := uint((gpclkPin % 10) * 3)
	mask := uint32(7 << shift)
	genRegs[0] = (genRegs[0] &^ mask) | (4 << shift) // ALT0 = GPCLK0 on GPIO4

	s := &FMSession{
		mb: mb, handle: h, bus: bus, blob: blob, memf: memf,
		dmaRegs: dmaRegs, dmaRaw: dmaRaw, dmaf: dmaf,
		pwmRegs: pwmRegs, pwmRaw: pwmRaw, pwmf: pwmf,
		genRegs: genRegs, genRaw: genRaw, genf: genf, savedGPFSEL0: origGPFSEL0,
		clkRegs: clkRegs, clkRaw: clkRaw, clkf: clkf,
		savedPWMCTL: savedCTL, savedPWMDIV: savedDIV, pwmClockTouched: true,
		savedGP0CTL: savedGP0CTL, savedGP0DIV: savedGP0DIV, gp0ClockTouched: true,
		savedPLLDFrac: savedPLLDFrac, plldTouched: true,
		dmaCh: dmaCh, fifoLen: fifoLen, cbMem: cbMem,
	}
	registerLiveSession(s)
	if err := s.buildLinearChain(fifoLen, numCB, cbMem); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

func (s *FMSession) gpuPhysForByteOff(off int) uint32 {
	if off < 0 || off > len(s.blob) {
		return 0
	}
	return uint32(uint64(s.bus) + uint64(off))
}

func putDMAControlBlock(blob []byte, byteOff int, ti, src, dst, txLen, stride, next uint32) error {
	if byteOff < 0 || byteOff+cbBytes > len(blob) {
		return fmt.Errorf("pibcm: CB byteOff %d out of range (len=%d)", byteOff, len(blob))
	}
	b := blob[byteOff : byteOff+cbBytes]
	binary.LittleEndian.PutUint32(b[0:], ti)
	binary.LittleEndian.PutUint32(b[4:], src)
	binary.LittleEndian.PutUint32(b[8:], dst)
	binary.LittleEndian.PutUint32(b[12:], txLen)
	binary.LittleEndian.PutUint32(b[16:], stride)
	binary.LittleEndian.PutUint32(b[20:], next)
	binary.LittleEndian.PutUint32(b[24:], 0)
	binary.LittleEndian.PutUint32(b[28:], 0)
	return nil
}

func (s *FMSession) buildLinearChain(fifoLen, numCB, cbMem int) error {
	if numCB*cbBytes > cbMem {
		return fmt.Errorf("pibcm: CB region %d B < %d CBs", cbMem, numCB)
	}
	blob := s.blob
	tiGp := uint32(DMAInfoNoWideBursts | DMAInfoWaitResp)
	tiPWM := uint32(DMAInfoNoWideBursts | DMAInfoWaitResp | DMAInfoDREQ | (DREQPWMTX << 16))

	for i := 0; i < fifoLen; i++ {
		aOff := i * 2 * cbBytes
		bOff := aOff + cbBytes
		userOff := s.cbMem + i*4
		srcUser := s.gpuPhysForByteOff(userOff)
		nextA := s.gpuPhysForByteOff(bOff)
		srcA := s.gpuPhysForByteOff(aOff)
		var nextB uint32
		if i == fifoLen-1 {
			nextB = 0
		} else {
			nextB = s.gpuPhysForByteOff((i + 1) * 2 * cbBytes)
		}
		if err := putDMAControlBlock(blob, aOff, tiGp, srcUser, BusPLLDFrac, 4, 0, nextA); err != nil {
			return err
		}
		if err := putDMAControlBlock(blob, bOff, tiPWM, srcA, BusPWMFIFO, 4, 0, nextB); err != nil {
			return err
		}
	}
	return nil
}

func (s *FMSession) dmaIdx() int { return s.dmaCh * (0x40 / 4) }

func (s *FMSession) dmaReset() {
	if s.dmaRegs == nil {
		return
	}
	idx := s.dmaIdx()
	s.dmaRegs[idx+DMARegCS] = DMACsReset
	time.Sleep(2 * time.Millisecond)
}

func (s *FMSession) dmaStart(firstCBBusAddr uint32) {
	if s.dmaRegs == nil {
		return
	}
	idx := s.dmaIdx()
	s.dmaReset()
	s.dmaRegs[idx+DMARegConBlkAD] = 0
	time.Sleep(time.Millisecond)
	s.dmaRegs[idx+DMARegDebug] = 7
	time.Sleep(time.Millisecond)
	s.dmaRegs[idx+DMARegConBlkAD] = firstCBBusAddr
	if len(s.dmaRegs) > DMARegGlobalEnable {
		// BCM2711 often boots with channels masked off; ENABLE lives past old 0xF00 map length.
		s.dmaRegs[DMARegGlobalEnable] |= 1 << uint32(s.dmaCh)
	}
	pri := uint32(7<<16 | 7<<20)
	s.dmaRegs[idx+DMARegCS] = pri | DMACsDisDebug | DMACsActive
}

func (s *FMSession) dmaStop() {
	if s.dmaRegs == nil {
		return
	}
	idx := s.dmaIdx()
	s.dmaRegs[idx+DMARegCS] = DMACsReset
	time.Sleep(2 * time.Millisecond)
	s.dmaRegs[idx+DMARegCS] = DMACsInt | DMACsEnd
	time.Sleep(time.Millisecond)
	s.dmaRegs[idx+DMARegConBlkAD] = 0
}

func (s *FMSession) dmaRunning() bool {
	if s.dmaRegs == nil {
		return false
	}
	idx := s.dmaIdx()
	return s.dmaRegs[idx+DMARegCS]&DMACsActive != 0
}

// FillPLLDFracWords writes modulated PLLD fractional register words into the session's DMA buffer.
func (s *FMSession) FillPLLDFracWords(carrierHz int64, deviation float64, symbols []float64) {
	user := s.UserSlice()
	if len(user) < len(symbols) {
		return
	}
	xosc := uint64(xoscHz)
	clk := s.clkRegs

	// Read current PLLD settings:
	ctrl := clk[IdxPLLD_CTRL]
	per := uint64(clk[IdxPLLD_PER])
	pdiv := uint64((ctrl >> 12) & 7)
	if pdiv == 0 {
		pdiv = 1
	}
	ndiv := uint64(ctrl & 0x3ff)
	denom := uint64((2 * per) >> 1)
	if denom == 0 {
		denom = 1
	}

	// Fixed GPCLK0 divisor from Open (already validated); keep FSK math identical for in-range carriers.
	pllHz := readPLLDPeriphHz(clk)
	d, err := ComputeGPCLKDivider(pllHz, carrierHz)
	if err != nil {
		return
	}
	gpclkDivisor := float64(d.Div) + float64(d.Frac)/4096.0

	// Fill the PLLD_FRAC register words:
	for i, sym := range symbols {
		f_out := float64(carrierHz) + sym*deviation
		f_pll := f_out * gpclkDivisor

		val := (f_pll * float64(denom*pdiv) / float64(xosc)) - float64(ndiv)
		if val < 0 {
			val = 0
		}
		fracVal := uint32(1048576.0 * val)
		if fracVal > 0xFFFFF {
			fracVal = 0xFFFFF
		}
		user[i] = CMPasswd | (fracVal & 0xFFFFF)
	}
}

// Run starts DMA and waits until the linear chain finishes, ctx cancelled, or timeout.
func (s *FMSession) Run(ctx context.Context, timeout time.Duration) error {
	s.dmaStart(s.gpuPhysForByteOff(0))
	t := time.NewTimer(timeout)
	defer t.Stop()
	tick := time.NewTicker(4 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			s.dmaStop()
			return ctx.Err()
		case <-t.C:
			s.dmaStop()
			return fmt.Errorf("pibcm: dma timeout")
		case <-tick.C:
			if !s.dmaRunning() {
				s.dmaStop()
				return nil
			}
		}
	}
}

// Close stops DMA and releases resources. Idempotent; restores PLLD_FRAC, GPCLK0, PWM, and GPIO4.
func (s *FMSession) Close() error {
	if s == nil {
		return nil
	}
	unregisterLiveSession(s)
	s.closeMu.Lock()
	defer s.closeMu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true

	if s.dmaRegs != nil {
		s.dmaStop()
	}
	if s.pwmRegs != nil {
		s.pwmRegs[IdxPWMCTL] = PWMCTLCLRF
		time.Sleep(50 * time.Microsecond)
		s.pwmRegs[IdxPWMDMAC] = 0
		s.pwmRegs[IdxPWMCTL] = 0
	}
	if s.genRegs != nil {
		s.genRegs[0] = s.savedGPFSEL0
	}
	var errs []error
	// Restore PLLD before bringing GPCLK0 back to its pre-session programming.
	if s.plldTouched && s.clkRegs != nil {
		restorePLLDFrac(s.clkRegs, s.savedPLLDFrac)
		s.plldTouched = false
	}
	if s.gp0ClockTouched && s.clkRegs != nil {
		errs = append(errs, restoreGP0Clock(s.clkRegs, s.savedGP0CTL, s.savedGP0DIV))
		s.gp0ClockTouched = false
	}
	if s.pwmClockTouched && s.clkRegs != nil {
		errs = append(errs, restorePWMClock(s.clkRegs, s.savedPWMCTL, s.savedPWMDIV))
		s.pwmClockTouched = false
	}
	if len(s.blob) > 0 {
		errs = append(errs, unix.Munmap(s.blob))
		s.blob = nil
	}
	if s.memf != nil {
		errs = append(errs, s.memf.Close())
		s.memf = nil
	}
	if len(s.dmaRaw) > 0 {
		errs = append(errs, unix.Munmap(s.dmaRaw))
		s.dmaRaw = nil
		s.dmaRegs = nil
	}
	if s.dmaf != nil {
		errs = append(errs, s.dmaf.Close())
		s.dmaf = nil
	}
	if len(s.pwmRaw) > 0 {
		errs = append(errs, unix.Munmap(s.pwmRaw))
		s.pwmRaw = nil
		s.pwmRegs = nil
	}
	if s.pwmf != nil {
		errs = append(errs, s.pwmf.Close())
		s.pwmf = nil
	}
	if len(s.clkRaw) > 0 {
		errs = append(errs, unix.Munmap(s.clkRaw))
		s.clkRaw = nil
		s.clkRegs = nil
	}
	if s.clkf != nil {
		errs = append(errs, s.clkf.Close())
		s.clkf = nil
	}
	if len(s.genRaw) > 0 {
		errs = append(errs, unix.Munmap(s.genRaw))
		s.genRaw = nil
		s.genRegs = nil
	}
	if s.genf != nil {
		errs = append(errs, s.genf.Close())
		s.genf = nil
	}
	if s.mb != nil && s.handle != 0 {
		_ = s.mb.MemUnlock(s.handle)
		errs = append(errs, s.mb.MemFree(s.handle))
		s.handle = 0
	}
	if s.mb != nil {
		errs = append(errs, s.mb.Close())
		s.mb = nil
	}
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}

// UserSlice returns the uint32 sample table backing GPCLK writes (same length as fifoLen).
func (s *FMSession) UserSlice() []uint32 {
	off := s.cbMem
	need := off + 4*s.fifoLen
	if off < 0 || need > len(s.blob) || off%4 != 0 {
		return nil
	}
	return unsafe.Slice((*uint32)(unsafe.Pointer(&s.blob[off])), s.fifoLen)
}
