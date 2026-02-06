package protocol_test

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/tkalus-forks/selphy/internal/protocol"
)

func TestPacket(t *testing.T) {
	payload := []byte{0x01, 0x02, 0x03}
	pkt := protocol.Packet(protocol.MsgDiscover, payload)

	if len(pkt) != protocol.HeaderLen+len(payload) {
		t.Fatalf("expected length %d, got %d", protocol.HeaderLen+len(payload), len(pkt))
	}
	if !bytes.Equal(pkt[0:4], []byte(protocol.Magic)) {
		t.Fatalf("expected magic %q, got %q", protocol.Magic, pkt[0:4])
	}
	if cmd := binary.BigEndian.Uint16(pkt[4:6]); cmd != protocol.MsgDiscover {
		t.Fatalf("expected command %x, got %x", protocol.MsgDiscover, cmd)
	}
	if payloadLen := binary.BigEndian.Uint32(pkt[12:16]); payloadLen != uint32(len(payload)) {
		t.Fatalf("expected payload length %d, got %d", len(payload), payloadLen)
	}
	if !bytes.Equal(pkt[protocol.HeaderLen:], payload) {
		t.Fatalf("payload mismatch")
	}
}
