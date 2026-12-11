package wol

import (
	"net"
	"fmt"
	"bytes"
)

func Send(mac, broadcastAddr string) error {
	hwAddr, err := net.ParseMAC(mac)
	if err != nil {
		return fmt.Errorf("invalid MAC %q: %w", mac, err)
	}
	
	if len(hwAddr) != 6 {
		return fmt.Errorf("MAC %q is %d bytes, want 6", mac, len(hwAddr))
	}
	
	packet := buildPacket(hwAddr)
	
	conn, err := net.Dial("udp", broadcastAddr)
	if err != nil {
		return fmt.Errorf("opening UDP socket to %s: %w", broadcastAddr, err)
	}
	defer conn.Close()
	
	if _, err := conn.Write(packet); err != nil {
		return fmt.Errorf("sending magic packet: %w", err)
	}
	
	return nil
}

func buildPacket(hwAddr net.HardwareAddr) []byte {
	packet := make([]byte, 0, 6+16*len(hwAddr))
	packet = append(packet, bytes.Repeat([]byte{0xFF}, 6)...)
	for range 16 { 
		packet = append(packet, hwAddr...)
	}
	return packet
}