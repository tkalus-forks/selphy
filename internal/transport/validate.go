package transport

import "github.com/tkalus-forks/selphy/internal/protocol"

func IsCPNP(data []byte) bool {
	return len(data) >= protocol.HeaderLen && string(data[0:4]) == protocol.Magic
}
