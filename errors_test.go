package wgnet

import (
	"encoding/base64"
	"errors"
	"net/netip"
	"testing"
)

func TestInvalidKeyErrorKeepsCause(t *testing.T) {
	const badKey = "not base64!"

	newConf := func() *Configuration {
		c := NewDefaultConfiguration()
		c.MyIPv4 = netip.MustParseAddr("10.0.0.1")
		c.PrivateKey = RandomKey().Private()
		return c
	}

	tests := []struct {
		name string
		call func(t *testing.T) error
	}{
		{"private key", func(*testing.T) error {
			c := newConf()
			c.PrivateKey = badKey
			_, err := NewDevice(c)
			return err
		}},
		{"server public key", func(*testing.T) error {
			c := newConf()
			c.ServerPublicKey = badKey
			_, err := NewDevice(c)
			return err
		}},
		{"peer public key", func(t *testing.T) error {
			d, err := NewDevice(newConf())
			if err != nil {
				t.Fatalf("NewDevice: %v", err)
			}
			defer func() { _ = d.Close() }()
			return d.AddPeer(badKey, netip.MustParseAddr("10.0.0.2"))
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call(t)
			var corrupt base64.CorruptInputError
			if !errors.As(err, &corrupt) {
				t.Fatalf("error %v does not wrap base64.CorruptInputError", err)
			}
			if corrupt != 3 {
				t.Errorf("corrupt byte at %d, want 3", corrupt)
			}
		})
	}
}
