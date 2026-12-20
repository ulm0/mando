package can

import (
	"fmt"
	"net"
	"syscall"
	"unsafe"
)

const (
	afCAN  = 29 // AF_CAN
	canRAW = 1  // CAN_RAW
)

// sockaddrCAN is struct sockaddr_can (24 bytes on 64-bit Linux): family, ifindex, then the
// address union, unused for CAN_RAW.
type sockaddrCAN struct {
	Family  uint16
	_       uint16
	Ifindex int32
	_       [16]byte
}

// Socket is a CAN_RAW socket bound to one interface. Reads see every frame on the bus;
// writes go out only through a Guard (see Writer).
type Socket struct{ fd int }

// Open binds a CAN_RAW socket to iface (for example "can0").
func Open(iface string) (*Socket, error) {
	ifi, err := net.InterfaceByName(iface)
	if err != nil {
		return nil, fmt.Errorf("can: %s: %w", iface, err)
	}
	fd, err := syscall.Socket(afCAN, syscall.SOCK_RAW|syscall.SOCK_CLOEXEC, canRAW)
	if err != nil {
		return nil, fmt.Errorf("can: socket: %w", err)
	}
	sa := sockaddrCAN{Family: afCAN, Ifindex: int32(ifi.Index)}
	if _, _, e := syscall.Syscall(syscall.SYS_BIND, uintptr(fd), uintptr(unsafe.Pointer(&sa)), unsafe.Sizeof(sa)); e != 0 {
		syscall.Close(fd)
		return nil, fmt.Errorf("can: bind %s: %w", iface, e)
	}
	return &Socket{fd: fd}, nil
}

// Read blocks until the next frame.
func (s *Socket) Read() (Frame, error) {
	b := make([]byte, FrameSize)
	for {
		n, err := syscall.Read(s.fd, b)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return Frame{}, err
		}
		return Unmarshal(b[:n])
	}
}

func (s *Socket) write(f Frame) error {
	b, err := f.Marshal()
	if err != nil {
		return err
	}
	_, err = syscall.Write(s.fd, b)
	return err
}

// Close closes the socket.
func (s *Socket) Close() error { return syscall.Close(s.fd) }
