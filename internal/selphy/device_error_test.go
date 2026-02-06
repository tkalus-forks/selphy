package selphy_test

import (
	"errors"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/tkalus-forks/selphy/internal/selphy"
)

type timeoutErr struct{}

func (timeoutErr) Error() string   { return "timeout" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }

type fakeUDPConn struct {
	readErr       error
	readData      []byte
	writeErr      error
	deadlineError error
}

func (f *fakeUDPConn) Read(b []byte) (int, error) {
	if f.readErr != nil {
		return 0, f.readErr
	}
	n := copy(b, f.readData)
	return n, nil
}

func (f *fakeUDPConn) WriteTo(b []byte, _ net.Addr) (int, error) {
	if f.writeErr != nil {
		return 0, f.writeErr
	}
	return len(b), nil
}

func (f *fakeUDPConn) SetReadDeadline(_ time.Time) error {
	return f.deadlineError
}

func (f *fakeUDPConn) Close() error { return nil }

type fakeTCPConn struct {
	readErr       error
	readData      []byte
	deadlineError error
}

func (f *fakeTCPConn) Read(b []byte) (int, error) {
	if f.readErr != nil {
		return 0, f.readErr
	}
	n := copy(b, f.readData)
	return n, nil
}

func (f *fakeTCPConn) Write(b []byte) (int, error) {
	return len(b), nil
}

func (f *fakeTCPConn) SetReadDeadline(_ time.Time) error {
	return f.deadlineError
}

func (f *fakeTCPConn) Close() error { return nil }

func newTestPrinter(t *testing.T, udp selphy.UDPConn) *selphy.Printer {
	t.Helper()
	p := selphy.NewPrinterForTest("", "127.0.0.1:0", selphy.DeviceDeps{
		ListenUDP: func(_ string, _ *net.UDPAddr) (selphy.UDPConn, error) {
			return udp, nil
		},
	}, slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{})))
	return p
}

func TestWaitUDPTimeoutIgnored(t *testing.T) {
	p := newTestPrinter(t, &fakeUDPConn{readErr: timeoutErr{}})
	if err := selphy.WaitUDPForTest(p); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestWaitUDPProtocolErrorIgnored(t *testing.T) {
	p := newTestPrinter(t, &fakeUDPConn{readData: []byte("NOPE")})
	if err := selphy.WaitUDPForTest(p); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestWaitTCPTimeoutIgnored(t *testing.T) {
	p := newTestPrinter(t, &fakeUDPConn{readErr: timeoutErr{}})
	selphy.SetTCPConnForTest(p, &fakeTCPConn{readErr: timeoutErr{}})
	if err := selphy.WaitTCPForTest(p); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestWaitTCPBadMagicIgnored(t *testing.T) {
	p := newTestPrinter(t, &fakeUDPConn{readErr: timeoutErr{}})
	selphy.SetTCPConnForTest(p, &fakeTCPConn{readData: []byte("NOPE")})
	if err := selphy.WaitTCPForTest(p); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}

func TestWaitTCPErrorReturned(t *testing.T) {
	p := newTestPrinter(t, &fakeUDPConn{readErr: timeoutErr{}})
	selphy.SetTCPConnForTest(p, &fakeTCPConn{readErr: errors.New("boom")})
	if err := selphy.WaitTCPForTest(p); err == nil {
		t.Fatalf("expected error")
	}
}

func TestPrinterDestParsing(t *testing.T) {
	p := newTestPrinter(t, &fakeUDPConn{readErr: timeoutErr{}})
	dest := selphy.DestForTest(p)
	if dest == nil {
		t.Fatalf("expected dest")
	}
	if dest.Port != 0 {
		t.Fatalf("expected port 0 for 127.0.0.1:0, got %d", dest.Port)
	}

	p2 := selphy.NewPrinterForTest("", "127.0.0.1:9999", selphy.DeviceDeps{
		ListenUDP: func(_ string, _ *net.UDPAddr) (selphy.UDPConn, error) {
			return &fakeUDPConn{readErr: timeoutErr{}}, nil
		},
	}, nil)
	dest2 := selphy.DestForTest(p2)
	if dest2.Port != 9999 {
		t.Fatalf("expected port 9999, got %d", dest2.Port)
	}
}
