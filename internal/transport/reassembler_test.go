package transport_test

import (
	"bytes"
	"testing"

	"github.com/tkalus-forks/selphy/internal/protocol"
	"github.com/tkalus-forks/selphy/internal/transport"
)

func TestReassemblerPush(t *testing.T) {
	msg1 := protocol.Packet(protocol.MsgDiscover, []byte{0x01, 0x02})
	msg2 := protocol.Packet(protocol.MsgStatus, []byte{0x03, 0x04, 0x05})

	cases := []struct {
		name     string
		chunks   [][]byte
		expected int
		err      error
	}{
		{
			name:     "single message",
			chunks:   [][]byte{msg1},
			expected: 1,
		},
		{
			name:     "split header",
			chunks:   [][]byte{msg1[:8], msg1[8:]},
			expected: 1,
		},
		{
			name:     "two messages in one chunk",
			chunks:   [][]byte{append(msg1, msg2...)},
			expected: 2,
		},
		{
			name:     "partial then remainder",
			chunks:   [][]byte{msg1[:len(msg1)-3], msg1[len(msg1)-3:]},
			expected: 1,
		},
		{
			name:     "bad magic",
			chunks:   [][]byte{bytes.Repeat([]byte{0xff}, len(msg1))},
			expected: 0,
			err:      transport.ErrBadMagic,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := &transport.Reassembler{}
			count := 0
			var gotErr error
			for _, chunk := range tc.chunks {
				msgs, err := r.Push(chunk)
				if err != nil {
					gotErr = err
					break
				}
				count += len(msgs)
			}

			if tc.err != nil && gotErr != tc.err {
				t.Fatalf("expected error %v, got %v", tc.err, gotErr)
			}
			if tc.err == nil && gotErr != nil {
				t.Fatalf("unexpected error %v", gotErr)
			}
			if count != tc.expected {
				t.Fatalf("expected %d messages, got %d", tc.expected, count)
			}
		})
	}
}
