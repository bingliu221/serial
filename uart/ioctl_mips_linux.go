//go:build linux && (mips || mipsle || mips64 || mips64le)

package uart

import "syscall"

// arch/mips/include/uapi/asm/ioctls.h
const (
	ioctlTCSBRK = 0x5405
	ioctlTCFLSH = 0x5407
)

type termios = syscall.Termios
