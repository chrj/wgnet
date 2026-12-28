package wgnet

import (
	"net"
	"net/netip"
	"runtime"
	"testing"
	"time"
)

// TestNewDeviceFailedStartReleasesDevice makes the start fail with a port that
// is in use. The goroutines of the device must stop.
func TestNewDeviceFailedStartReleasesDevice(t *testing.T) {
	pc, err := net.ListenPacket("udp4", "0.0.0.0:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = pc.Close() }()

	conf := NewDefaultConfiguration()
	conf.PrivateKey = RandomKey().Private()
	conf.MyIPv4 = netip.MustParseAddr("10.0.0.1")
	conf.ListenPort = pc.LocalAddr().(*net.UDPAddr).Port

	before := runtime.NumGoroutine()
	if dev, err := NewDevice(conf); err == nil {
		_ = dev.Close()
		t.Fatal("NewDevice gave no error for a port that is in use")
	}

	deadline := time.Now().Add(5 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("goroutines = %d, want at most %d", runtime.NumGoroutine(), before)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
