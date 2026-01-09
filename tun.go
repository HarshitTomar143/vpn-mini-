package main

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	tunDevice = "/dev/net/tun"

	IFF_TUN   = 0x0001
	IFF_NO_PI = 0x1000

	IFNAMSIZ  = 16
	TUNSETIFF = 0x400454ca
)

type ifreq struct {
	Name  [IFNAMSIZ]byte
	Flags uint16
	_     [22]byte
}

func createTun(name string) (*os.File, error) {
	file, err := os.OpenFile(tunDevice, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}

	var req ifreq
	copy(req.Name[:], name)
	req.Flags = IFF_TUN | IFF_NO_PI

	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		file.Fd(),
		uintptr(TUNSETIFF),
		uintptr(unsafe.Pointer(&req)),
	)
	if errno != 0 {
		return nil, fmt.Errorf("ioctl TUNSETIFF failed: %v", errno)
	}

	return file, nil
}
