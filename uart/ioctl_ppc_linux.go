//go:build linux && (ppc64 || ppc64le)

package uart

// arch/powerpc/include/uapi/asm/ioctls.h
const (
	ioctlTCSBRK = 0x2000741d
	ioctlTCFLSH = 0x2000741f
)

// arch/powerpc/include/uapi/asm/termbits.h; syscall.Termios on ppc64 uses
// glibc's layout where Line precedes Cc, shifting Cc by one byte.
type termios struct {
	Iflag  uint32
	Oflag  uint32
	Cflag  uint32
	Lflag  uint32
	Cc     [19]uint8
	Line   uint8
	Ispeed uint32
	Ospeed uint32
}
