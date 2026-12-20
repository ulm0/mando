package can

import (
	"bytes"
	"errors"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	cases := []Frame{
		{ID: 0x3F5, Len: 3, Data: [8]byte{1, 2, 3}},
		{ID: 0x18DAF110, Extended: true, Len: 8, Data: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}},
		{ID: 0x7FF, Remote: true},
	}
	for _, f := range cases {
		b, err := f.Marshal()
		if err != nil {
			t.Fatalf("%v: %v", f, err)
		}
		g, err := Unmarshal(b)
		if err != nil {
			t.Fatal(err)
		}
		if g != f {
			t.Fatalf("got %+v, want %+v", g, f)
		}
	}
}

func TestUnmarshalLayout(t *testing.T) {
	// 0x123, dlc 2, data AA BB: the kernel's struct can_frame, little-endian id
	b := []byte{0x23, 0x01, 0, 0, 2, 0, 0, 0, 0xAA, 0xBB, 0, 0, 0, 0, 0, 0}
	f, err := Unmarshal(b)
	if err != nil {
		t.Fatal(err)
	}
	if f.ID != 0x123 || f.Extended || !bytes.Equal(f.Payload(), []byte{0xAA, 0xBB}) || f.String() != "123#AABB" {
		t.Fatalf("got %+v (%s)", f, f)
	}
}

func TestRejects(t *testing.T) {
	if _, err := Unmarshal(make([]byte, 8)); !errors.Is(err, ErrShort) {
		t.Fatalf("short: %v", err)
	}
	b := make([]byte, FrameSize)
	b[4] = 9
	if _, err := Unmarshal(b); !errors.Is(err, ErrLength) {
		t.Fatalf("dlc 9: %v", err)
	}
	if _, err := (Frame{ID: 0x800}).Marshal(); !errors.Is(err, ErrID) {
		t.Fatalf("11-bit id 0x800: %v", err)
	}
	if _, err := (Frame{ID: 1, Error: true}).Marshal(); err == nil {
		t.Fatal("error frame marshalled")
	}
}
