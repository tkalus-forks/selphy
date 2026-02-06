package protocol

import "encoding/binary"

const (
	Magic = "CPNP"

	MsgDiscover = 0x101
	MsgStartTCP = 0x110
	MsgID       = 0x130
	MsgStatus   = 0x120
	MsgData     = 0x121
)

const HeaderLen = 16

func Packet(command uint16, payload []byte) []byte {
	ret := make([]byte, HeaderLen, HeaderLen+len(payload))

	copy(ret[0:], []byte(Magic))
	binary.BigEndian.PutUint16(ret[4:], command)
	binary.BigEndian.PutUint16(ret[14:], uint16(len(payload)))
	ret = ret[:len(ret)+len(payload)]
	copy(ret[HeaderLen:], payload)

	return ret
}
