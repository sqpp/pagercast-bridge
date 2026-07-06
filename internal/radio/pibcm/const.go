package pibcm

// BCM peripheral bus address (VideoCore view) used in DMA destination fields.
const PhysBus = 0x7E000000

// Block offsets from peripheral base (ARM physical window).
const (
	OffDMA     = 0x00007000
	OffDMALen  = 0x1000 // must include 0xff0 DMA_ENABLE (global channel enables)
	OffCLK     = 0x00101000
	OffCLKLen  = 0x1660
	OffPWM     = 0x0020C000
	OffPWMLen  = 0x28
	OffPCM     = 0x00203000
	OffPCMLen  = 0x24
	OffGeneral = 0x00200000
	OffGenLen  = 0xD0
)

// Word indices within CLK block (same as librpitx gpio.h: /4).
const (
	IdxGPCLK0Ctl = 0x70 / 4
	IdxGPCLK0Div = 0x74 / 4

	IdxCORECLK_CNTL = 0x08 / 4
	IdxCORECLK_DIV  = 0x0c / 4
	IdxEMMCCLK_CNTL = 0x1c0 / 4
	IdxEMMCCLK_DIV  = 0x1c4 / 4

	IdxCM_PLLC     = 0x108 / 4
	IdxPLLC_CTRL   = 0x1120 / 4
	IdxPLLC_FRAC   = 0x1220 / 4
	IdxPLLC_CORE0  = 0x1320 / 4
	IdxPLLC_PER    = 0x1520 / 4

	IdxPLLD_CTRL = 0x1140 / 4
	IdxPLLD_FRAC = 0x1240 / 4
	IdxPLLD_PER  = 0x1540 / 4
)

// Word indices within PWM block.
const (
	IdxPWMFIFO = 0x18 / 4
	IdxPWMCTL  = 0x00 / 4
	IdxPWMDMAC = 0x08 / 4
	IdxPWMRNG1 = 0x10 / 4
	IdxPWMRNG2 = 0x20 / 4
)

// Word indices within clock manager block (offset OffCLK from peripheral base).
const (
	IdxCMPWMCTL = 0xa0 / 4
	IdxCMPWMDIV = 0xa4 / 4
)

// CM clock control password (top byte) and source ids (bits 0–3).
const (
	CMPasswd    = 0x5A000000
	CMSrcXOSC   = 1
	CMSrcPLLD   = 6
	CMCTLBusy   = 1 << 7
)

// PWM control bits (librpitx gpio.h).
const (
	PWMCTLCLRF   = 1 << 6
	PWMCTLUSEF1  = 1 << 5
	PWMCTLRPTL1  = 1 << 2
	PWMCTLMODE1  = 1 << 1
	PWMCTLPWEN1  = 1 << 0
	PWMDMACENAB  = 1 << 31
	PWMDMACTHRSH = (15 << 8) | (15 << 0)
)

// Bus addresses for DMA destination (VideoCore bus view).
const (
	BusGPCLK0Div = PhysBus + OffCLK + IdxGPCLK0Div*4
	BusPLLDFrac  = PhysBus + OffCLK + IdxPLLD_FRAC*4
	BusPWMFIFO   = PhysBus + OffPWM + IdxPWMFIFO*4
)

// DMA engine register indices (per channel stride 0x40).
// DMARegGlobalEnable is one register for all channels (not per-channel stride).
const (
	DMARegCS             = 0x00 / 4
	DMARegConBlkAD       = 0x04 / 4
	DMARegDebug          = 0x20 / 4
	DMARegGlobalEnable   = 0xff0 / 4
)

// DMA CS bits (librpitx gpio.h).
const (
	DMACsReset    = 1 << 31
	DMACsInt      = 1 << 2
	DMACsEnd      = 1 << 1
	DMACsActive   = 1 << 0
	DMACsDisDebug = 1 << 29
)

// DMA TI bits (dma.h).
const (
	DMAInfoNoWideBursts = 1 << 26
	DMAInfoWaitResp     = 1 << 3
	DMAInfoDREQ         = 1 << 6
)

const (
	DREQPWMTX = 5
	DREQPCMTX = 2
)

// Mailbox memory flags (GPU alloc).
const (
	MemFlagDirect           = 1 << 2
	MemFlagCoherent         = 2 << 2
	MemFlagL1NonAllocating  = MemFlagDirect | MemFlagCoherent
	MemFlagZero             = 1 << 4
	MemFlagNoInit           = 1 << 5
	MemFlagHintPermalock    = 1 << 6
	MemFlagAllocUncachedPi4 = MemFlagHintPermalock | MemFlagNoInit | MemFlagDirect
	MemFlagAllocUncachedPi3 = MemFlagHintPermalock | MemFlagNoInit | MemFlagL1NonAllocating
)

// Property tags (firmware wiki).
const (
	TagAllocMem = 0x0003000c
	TagLockMem  = 0x0003000d
	TagUnlockMem = 0x0003000e
	TagFreeMem  = 0x0003000f
)

const (
	MBoxRequest  = 0
	MBoxResponse = 0x80000000
)

const pageSize = 4096

// MaxFMDMASamples is the largest linear GPCLK+PWM DMA fifo supported by OpenFMSession (GPU alloc + CB ring size).
const MaxFMDMASamples = 65536
