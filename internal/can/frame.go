// Package can reads and writes classic CAN frames over Linux SocketCAN, with no dependency outside the standard library.
package can

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// FrameSize is the size of struct can_frame in <linux/can.h>.
const FrameSize = 16

const (
	flagEFF = 0x80000000 // extended (29-bit) id
	flagRTR = 0x40000000 // remote transmission request
	flagERR = 0x20000000 // error frame
	maskSFF = 0x000007FF
	maskEFF = 0x1FFFFFFF
)

// Frame is one classic CAN frame (up to 8 data bytes).
type Frame struct {
	ID       uint32
	Extended bool
	Remote   bool
	Error    bool
	Len      uint8
	Data     [8]byte
}

var (
	ErrShort  = errors.New("can: frame shorter than 16 bytes")
	ErrLength = errors.New("can: data length over 8")
	ErrID     = errors.New("can: id out of range")
)

// Payload returns the frame's data bytes.
func (f Frame) Payload() []byte { return f.Data[:f.Len] }

func (f Frame) String() string {
	if f.Extended {
		return fmt.Sprintf("%08X#%X", f.ID, f.Payload())
	}
	return fmt.Sprintf("%03X#%X", f.ID, f.Payload())
}

// Unmarshal decodes a struct can_frame (host byte order is little-endian on both target boards).
func Unmarshal(b []byte) (Frame, error) {
	if len(b) < FrameSize {
		return Frame{}, ErrShort
	}
	raw := binary.LittleEndian.Uint32(b[0:4])
	f := Frame{Extended: raw&flagEFF != 0, Remote: raw&flagRTR != 0, Error: raw&flagERR != 0, Len: b[4]}
	if f.Extended {
		f.ID = raw & maskEFF
	} else {
		f.ID = raw & maskSFF
	}
	if f.Len > 8 {
		return Frame{}, ErrLength
	}
	copy(f.Data[:], b[8:16])
	return f, nil
}

// Marshal encodes the frame as a struct can_frame. Error frames cannot be sent.
func (f Frame) Marshal() ([]byte, error) {
	if f.Len > 8 {
		return nil, ErrLength
	}
	if f.Error {
		return nil, errors.New("can: error frames are not sent")
	}
	raw := f.ID
	if f.Extended {
		if f.ID > maskEFF {
			return nil, ErrID
		}
		raw |= flagEFF
	} else if f.ID > maskSFF {
		return nil, ErrID
	}
	if f.Remote {
		raw |= flagRTR
	}
	b := make([]byte, FrameSize)
	binary.LittleEndian.PutUint32(b[0:4], raw)
	b[4] = f.Len
	copy(b[8:16], f.Data[:])
	return b, nil
}
