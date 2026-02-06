package selphy_test

import (
	"encoding/binary"
	"testing"

	"github.com/tkalus-forks/selphy/internal/selphy"
)

func TestFileHeader(t *testing.T) {
	r := selphy.NewImgReaderForTest(1234, 640, 480)

	offset := uint32(10)
	length := uint32(20)
	buf := selphy.FileHeaderForTest(r, offset, length)

	if len(buf) != 0x68 {
		t.Fatalf("expected header length %d, got %d", 0x68, len(buf))
	}
	if buf[0x02] != 1 {
		t.Fatalf("expected buf[0x02] = 1, got %d", buf[0x02])
	}
	if got := binary.LittleEndian.Uint32(buf[0x04:]); got != length+uint32(len(buf)) {
		t.Fatalf("expected length %d, got %d", length+uint32(len(buf)), got)
	}
	if buf[0x0c] != 1 {
		t.Fatalf("expected buf[0x0c] = 1, got %d", buf[0x0c])
	}
	if got := binary.LittleEndian.Uint32(buf[0x14:]); got != 1234 {
		t.Fatalf("expected file size %d, got %d", 1234, got)
	}
	if got := binary.LittleEndian.Uint32(buf[0x18:]); got != 640 {
		t.Fatalf("expected width %d, got %d", 640, got)
	}
	if got := binary.LittleEndian.Uint32(buf[0x1c:]); got != 480 {
		t.Fatalf("expected height %d, got %d", 480, got)
	}
	if got := binary.LittleEndian.Uint32(buf[0x60:]); got != offset {
		t.Fatalf("expected offset %d, got %d", offset, got)
	}
	if got := binary.LittleEndian.Uint32(buf[0x64:]); got != length {
		t.Fatalf("expected length %d, got %d", length, got)
	}
}
