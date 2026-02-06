package selphy_test

import (
	"context"
	"image"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/tkalus-forks/selphy/internal/printertest"
	"github.com/tkalus-forks/selphy/internal/selphy"
)

func TestPrinterWithFake(t *testing.T) {
	fake := printertest.New(printertest.Options{ChunkLength: 32})
	printerAddr, err := fake.Start()
	if err != nil {
		t.Fatalf("start fake: %v", err)
	}
	defer fake.Close()

	file, err := os.CreateTemp(t.TempDir(), "selphy-*.png")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	if err := png.Encode(file, img); err != nil {
		_ = file.Close()
		t.Fatalf("encode png: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close temp file: %v", err)
	}

	p := selphy.NewPrinter("", printerAddr)
	if err := p.AddJobPath(file.Name(), false); err != nil {
		t.Fatalf("add job: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := p.Start(ctx); err != nil {
		t.Fatalf("print: %v", err)
	}

	if _, _, count := fake.LastUDP(); count == 0 {
		t.Fatalf("expected udp traffic")
	}
	if _, _, count := fake.LastTCP(); count == 0 {
		t.Fatalf("expected tcp traffic")
	}
}
