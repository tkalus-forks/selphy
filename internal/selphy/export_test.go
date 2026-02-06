package selphy

import "log/slog"
import "net"

type DeviceDeps struct {
	ListenUDP UDPListenFunc
	DialTCP   TCPDialFunc
}

func NewPrinterForTest(printer_mac, printer_ip string, deps DeviceDeps, logger *slog.Logger) *Printer {
	p := newPrinterWithDeps(printer_mac, printer_ip, deviceDeps{listenUDP: deps.ListenUDP, dialTCP: deps.DialTCP})
	if logger != nil {
		p.SetLogger(logger)
	}
	return p
}

func SetUDPConnForTest(p *Printer, conn UDPConn) {
	p.dev.udps = conn
}

func SetTCPConnForTest(p *Printer, conn TCPConn) {
	p.dev.tcps = conn
}

func WaitUDPForTest(p *Printer) error {
	return p.dev.wait_udp()
}

func WaitTCPForTest(p *Printer) error {
	return p.dev.wait_tcp()
}

func DestForTest(p *Printer) *net.UDPAddr {
	return p.dev.dest
}

func NewImgReaderForTest(fsize int64, w, h int) *imgreader {
	return &imgreader{
		fsize: fsize,
		w:     w,
		h:     h,
	}
}

func FileHeaderForTest(r *imgreader, offset, length uint32) []byte {
	return r.file_header(offset, length)
}
