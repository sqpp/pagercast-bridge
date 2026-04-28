//go:build linux && (arm || arm64)

package pibcm

import (
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/unix"
)

// ioctlMboxProperty is _IOWR(100, 0, sizeof(void*)) for the mailbox property ioctl.
// All shifts use uintptr so linux/arm (32-bit) does not mix int|uintptr or overflow int shifts.
func ioctlMboxProperty() uintptr {
	const (
		iocNrshift   = 0
		iocTypeshift = 8
		iocSizeshift = 16
		iocDirshift  = 30
	)
	dir := uintptr(3) // _IOWR = _IOC_READ | _IOC_WRITE
	size := uintptr(unsafe.Sizeof(uintptr(0)))
	typ := uintptr(100)
	nr := uintptr(0)
	return (dir << iocDirshift) | (size << iocSizeshift) | (typ << iocTypeshift) | (nr << iocNrshift)
}

const mboxDev = "/dev/vcio"

type Mailbox struct {
	fd int
}

func OpenMailbox() (*Mailbox, error) {
	fd, err := unix.Open(mboxDev, unix.O_RDWR|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("pibcm: open %s: %w", mboxDev, err)
	}
	return &Mailbox{fd: fd}, nil
}

func (m *Mailbox) Close() error {
	if m == nil || m.fd < 0 {
		return nil
	}
	err := unix.Close(m.fd)
	m.fd = -1
	return err
}

func (m *Mailbox) property(buf []uint32) error {
	if len(buf) < 3 {
		return fmt.Errorf("pibcm: mailbox buffer too small")
	}
	req := ioctlMboxProperty()
	_, _, errno := unix.Syscall6(unix.SYS_IOCTL, uintptr(m.fd), req, uintptr(unsafe.Pointer(&buf[0])), 0, 0, 0)
	if errno != 0 {
		return fmt.Errorf("pibcm: ioctl mailbox: %w", errno)
	}
	if buf[1] != MBoxResponse {
		return fmt.Errorf("pibcm: mailbox failed code 0x%x", buf[1])
	}
	return nil
}

// MemAlloc returns a GPU memory handle (lock separately).
func (m *Mailbox) MemAlloc(size, align, flags uint32) (handle uint32, err error) {
	buf := make([]uint32, 32)
	i := 0
	buf[i] = 0 // total size bytes — patched
	i++
	buf[i] = MBoxRequest
	i++
	buf[i] = TagAllocMem
	i++
	buf[i] = 12 // value buffer size (bytes)
	i++
	buf[i] = 12 // request bytes
	i++
	buf[i] = size
	i++
	buf[i] = align
	i++
	buf[i] = flags
	i++
	buf[i] = 0 // end tag
	i++
	buf[0] = uint32(i * 4)
	if err := m.property(buf[:i]); err != nil {
		return 0, err
	}
	h, err := tagUint32(buf[:i], TagAllocMem)
	if err != nil {
		return 0, err
	}
	if h == 0 {
		return 0, fmt.Errorf("pibcm: mem_alloc returned handle 0")
	}
	return h, nil
}

// MemLock returns bus address for a locked allocation.
func (m *Mailbox) MemLock(handle uint32) (busAddr uint32, err error) {
	buf := make([]uint32, 16)
	i := 0
	buf[i] = 0
	i++
	buf[i] = MBoxRequest
	i++
	buf[i] = TagLockMem
	i++
	buf[i] = 4
	i++
	buf[i] = 4
	i++
	buf[i] = handle
	i++
	buf[i] = 0
	i++
	buf[0] = uint32(i * 4)
	if err := m.property(buf[:i]); err != nil {
		return 0, err
	}
	return tagUint32(buf[:i], TagLockMem)
}

func (m *Mailbox) MemUnlock(handle uint32) error {
	return m.oneWordTag(TagUnlockMem, handle)
}

func (m *Mailbox) MemFree(handle uint32) error {
	return m.oneWordTag(TagFreeMem, handle)
}

func (m *Mailbox) oneWordTag(tag, v uint32) error {
	buf := []uint32{
		7 * 4,
		MBoxRequest,
		tag,
		4,
		4,
		v,
		0,
	}
	buf[0] = uint32(len(buf) * 4)
	return m.property(buf)
}

// tagUint32 reads the first u32 value word for a tag in a mailbox response buffer.
func tagUint32(buf []uint32, wantTag uint32) (uint32, error) {
	p := 2
	for p < len(buf) && buf[p] != 0 {
		tag := buf[p]
		valBytes := int(buf[p+1])
		if tag == wantTag {
			if p+3 > len(buf) {
				return 0, fmt.Errorf("pibcm: tag 0x%x truncated", wantTag)
			}
			return buf[p+3], nil
		}
		p += 3 + (valBytes+3)/4
	}
	return 0, fmt.Errorf("pibcm: tag 0x%x not found", wantTag)
}

// MmapGPU maps locked GPU memory into this process (uncached view for ARM).
func MmapGPU(busAddr uint32, size int) ([]byte, *os.File, error) {
	phys := int64(busAddr &^ 0xC0000000)
	f, err := os.OpenFile("/dev/mem", os.O_RDWR|os.O_SYNC, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("pibcm: /dev/mem: %w", err)
	}
	b, err := unix.Mmap(int(f.Fd()), phys, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		f.Close()
		return nil, nil, fmt.Errorf("pibcm: mmap gpu mem: %w", err)
	}
	return b, f, nil
}
