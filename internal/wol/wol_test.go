package wol 

import (
	"bytes"
	"net"
	"testing"
)

func TestBuildPacket(t *testing.T) {
	hwAddr, err := net.ParseMAC("00:23:24:de:54:83")
	if err != nil {
		t.Fatal(err)
	}

	p := buildPacket(hwAddr)

	if len(p) != 102 {
		t.Fatalf("length = %d, want 102", len(p))
	}
	if !bytes.Equal(p[:6], bytes.Repeat([]byte{0xFF}, 6)) {
		t.Errorf("header = % x, want ff ff ff ff ff ff", p[:6])
	}
	for i := range 16 {
		start := 6 + i*6
		got := p[start : start+6]
		if !bytes.Equal(got, hwAddr) {
			t.Errorf("repetition %d = % x, want % x", i, got, []byte(hwAddr)) 
		}
	}
}

func TestSendRejectsBadMAC(t *testing.T) {
	if err := Send("not-a-mac", "127.0.0.1:9"); err == nil {
		t.Error("expected an error for an invalid MAC, got nil")
	}
}