package transport

import (
	"encoding/binary"
	"errors"

	"github.com/tkalus-forks/selphy/internal/protocol"
)

var ErrBadMagic = errors.New("invalid CPNP magic")

// Reassembler rebuilds full CPNP messages from a TCP byte stream.
type Reassembler struct {
	buf []byte
}

func (r *Reassembler) Push(data []byte) ([][]byte, error) {
	if len(data) == 0 {
		return nil, nil
	}

	r.buf = append(r.buf, data...)

	var messages [][]byte
	for {
		if len(r.buf) < protocol.HeaderLen {
			return messages, nil
		}
		if string(r.buf[0:4]) != protocol.Magic {
			r.buf = nil
			return messages, ErrBadMagic
		}

		payloadLen := binary.BigEndian.Uint32(r.buf[12:16])
		msgLen := protocol.HeaderLen + int(payloadLen)
		if msgLen > len(r.buf) {
			return messages, nil
		}

		msg := make([]byte, msgLen)
		copy(msg, r.buf[:msgLen])
		messages = append(messages, msg)
		r.buf = r.buf[msgLen:]
	}
}
