package selphy_test

import (
	"encoding/binary"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/tkalus-forks/selphy/internal/protocol"
	"github.com/tkalus-forks/selphy/internal/transport"
)

const defaultProps = "DES:Canon Selphy Test;"

type FakePrinterOptions struct {
	UDPAddr string
	MAC     net.HardwareAddr
	Props   string

	// ChunkLength controls the requested payload length for data requests.
	ChunkLength uint32
}

type FakePrinter struct {
	udpConn *net.UDPConn
	ip      net.IP

	mu     sync.Mutex
	mac    []byte
	props  string
	jobSeq uint16

	chunkLength uint32
	state       uint8

	listener net.Listener
	done     chan struct{}

	udpAddr string

	lastUDPCmd     uint16
	lastUDPPayload []byte
	udpCount       int

	lastTCPCmd     uint16
	lastTCPPayload []byte
	tcpCount       int
}

func NewFakePrinter(opts FakePrinterOptions) *FakePrinter {
	mac := opts.MAC
	if len(mac) == 0 {
		mac = net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x55}
	}
	props := opts.Props
	if props == "" {
		props = defaultProps
	}
	chunkLength := opts.ChunkLength
	if chunkLength == 0 {
		chunkLength = 16
	}

	return &FakePrinter{
		mac:         []byte(mac),
		props:       props,
		chunkLength: chunkLength,
		done:        make(chan struct{}),
		udpAddr:     opts.UDPAddr,
	}
}

func (p *FakePrinter) Start() (string, error) {
	addr := p.udpAddr
	if addr == "" {
		addr = "127.0.0.1:0"
	}
	udpAddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return "", err
	}
	conn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		return "", err
	}
	p.udpConn = conn
	p.ip = conn.LocalAddr().(*net.UDPAddr).IP
	if p.ip == nil || p.ip.IsUnspecified() {
		p.ip = net.ParseIP("127.0.0.1")
	}

	go p.serveUDP()

	udpLocal := conn.LocalAddr().(*net.UDPAddr)
	return net.JoinHostPort(p.ip.String(), fmt.Sprintf("%d", udpLocal.Port)), nil
}

func (p *FakePrinter) Close() {
	close(p.done)
	if p.udpConn != nil {
		_ = p.udpConn.Close()
	}
	p.mu.Lock()
	if p.listener != nil {
		_ = p.listener.Close()
		p.listener = nil
	}
	p.mu.Unlock()
}

func (p *FakePrinter) Addr() *net.UDPAddr {
	if p.udpConn == nil {
		return nil
	}
	return p.udpConn.LocalAddr().(*net.UDPAddr)
}

func (p *FakePrinter) serveUDP() {
	buf := make([]byte, 4096)
	for {
		_ = p.udpConn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		n, addr, err := p.udpConn.ReadFromUDP(buf)
		if err != nil {
			select {
			case <-p.done:
				return
			default:
				continue
			}
		}
		if !transport.IsCPNP(buf[:n]) {
			continue
		}
		p.handleUDP(buf[:n], addr)
	}
}

func (p *FakePrinter) handleUDP(msg []byte, addr *net.UDPAddr) {
	cmd := binary.BigEndian.Uint16(msg[4:6])
	cmdSeq := binary.BigEndian.Uint16(msg[8:10])
	jobSeq := binary.BigEndian.Uint16(msg[10:12])
	p.recordUDP(cmd, msg[protocol.HeaderLen:])

	switch cmd {
	case protocol.MsgDiscover:
		p.replyDiscover(addr, cmdSeq)
	case protocol.MsgID:
		p.replyID(addr, cmdSeq)
	case protocol.MsgStatus:
		p.replyStatus(addr, cmdSeq, jobSeq)
	case protocol.MsgStartTCP:
		p.replyStartTCP(addr, cmdSeq)
	default:
		return
	}
}

func (p *FakePrinter) replyDiscover(addr *net.UDPAddr, cmdSeq uint16) {
	body := make([]byte, 6+6+4)
	body[4] = 6
	body[5] = 4
	copy(body[6:12], p.mac)
	copy(body[12:16], p.ip.To4())

	p.replyUDP(addr, protocol.MsgDiscover, cmdSeq, 0, body)
}

func (p *FakePrinter) replyID(addr *net.UDPAddr, cmdSeq uint16) {
	body := append([]byte{0, 0}, []byte(p.props)...)
	p.replyUDP(addr, protocol.MsgID, cmdSeq, 0, body)
}

func (p *FakePrinter) replyStatus(addr *net.UDPAddr, cmdSeq uint16, jobSeq uint16) {
	body := p.statusBody()
	p.replyUDP(addr, protocol.MsgStatus, cmdSeq, jobSeq, body)
}

func (p *FakePrinter) replyStartTCP(addr *net.UDPAddr, cmdSeq uint16) {
	ln, port, err := p.startTCPListener()
	if err != nil {
		return
	}
	p.mu.Lock()
	p.listener = ln
	p.jobSeq++
	jobSeq := p.jobSeq
	p.mu.Unlock()

	body := make([]byte, 6)
	binary.BigEndian.PutUint16(body[4:6], uint16(port))

	p.replyUDP(addr, protocol.MsgStartTCP, cmdSeq, jobSeq, body)

	go p.acceptTCP(ln)
}

func (p *FakePrinter) startTCPListener() (net.Listener, int, error) {
	ln, err := net.Listen("tcp", fmt.Sprintf("%s:0", p.ip.String()))
	if err != nil {
		return nil, 0, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	return ln, port, nil
}

func (p *FakePrinter) acceptTCP(ln net.Listener) {
	conn, err := ln.Accept()
	if err != nil {
		return
	}
	defer func() { _ = conn.Close() }()

	reasm := &transport.Reassembler{}
	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			return
		}
		msgs, err := reasm.Push(buf[:n])
		if err != nil {
			return
		}
		for _, msg := range msgs {
			p.handleTCP(conn, msg)
		}
	}
}

func (p *FakePrinter) handleTCP(conn net.Conn, msg []byte) {
	cmd := binary.BigEndian.Uint16(msg[4:6])
	cmdSeq := binary.BigEndian.Uint16(msg[8:10])
	jobSeq := binary.BigEndian.Uint16(msg[10:12])
	p.recordTCP(cmd, msg[protocol.HeaderLen:])

	switch cmd {
	case protocol.MsgStatus:
		body := p.statusBody()
		p.replyTCP(conn, protocol.MsgStatus, cmdSeq, jobSeq, body)
	case protocol.MsgData:
		p.replyTCP(conn, protocol.MsgData, cmdSeq, jobSeq, []byte{})
	default:
		return
	}
}

func (p *FakePrinter) statusBody() []byte {
	p.mu.Lock()
	defer p.mu.Unlock()

	state := p.state
	switch state {
	case 0:
		p.state = 1
	case 1:
		p.state = 2
	case 2:
		p.state = 3
	}

	body := make([]byte, 0x20)
	body[0x12] = state
	if state == 2 {
		binary.LittleEndian.PutUint32(body[0x18:], 0)
		binary.LittleEndian.PutUint32(body[0x1c:], p.chunkLength)
	}
	return body
}

func (p *FakePrinter) replyUDP(addr *net.UDPAddr, cmd uint16, cmdSeq uint16, jobSeq uint16, payload []byte) {
	pkt := protocol.Packet(cmd, payload)
	binary.BigEndian.PutUint16(pkt[8:], cmdSeq)
	binary.BigEndian.PutUint16(pkt[10:], jobSeq)
	_, _ = p.udpConn.WriteToUDP(pkt, addr)
}

func (p *FakePrinter) replyTCP(conn net.Conn, cmd uint16, cmdSeq uint16, jobSeq uint16, payload []byte) {
	pkt := protocol.Packet(cmd, payload)
	binary.BigEndian.PutUint16(pkt[8:], cmdSeq)
	binary.BigEndian.PutUint16(pkt[10:], jobSeq)
	_, _ = conn.Write(pkt)
}

func (p *FakePrinter) recordUDP(cmd uint16, payload []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lastUDPCmd = cmd
	p.lastUDPPayload = append([]byte(nil), payload...)
	p.udpCount++
}

func (p *FakePrinter) recordTCP(cmd uint16, payload []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.lastTCPCmd = cmd
	p.lastTCPPayload = append([]byte(nil), payload...)
	p.tcpCount++
}

func (p *FakePrinter) LastUDP() (uint16, []byte, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.lastUDPCmd, append([]byte(nil), p.lastUDPPayload...), p.udpCount
}

func (p *FakePrinter) LastTCP() (uint16, []byte, int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.lastTCPCmd, append([]byte(nil), p.lastTCPPayload...), p.tcpCount
}
