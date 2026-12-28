package netx

import (
	"context"
	"net"
	"net/netip"
	"testing"
)

// loopbackAddr returns an address held by a loopback interface, standing in
// for a routed address parked on lo.
func loopbackAddr(t *testing.T) (netip.Addr, string) {
	t.Helper()
	ifaces, err := net.Interfaces()
	if err != nil {
		t.Skipf("cannot list interfaces: %v", err)
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback == 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			pfx, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			if ip, ok := netip.AddrFromSlice(pfx.IP); ok && ip.Unmap().Is4() {
				return ip.Unmap(), iface.Name
			}
		}
	}
	t.Skip("no loopback interface with an IPv4 address")
	return netip.Addr{}, ""
}

// A socket pinned to the loopback device cannot leave the host, so an address
// that lives there must pin the source address and nothing else. Pinning the
// device as well is what made every check time out for such an address.
func TestLoopbackAddressPinsSourceOnly(t *testing.T) {
	addr, _ := loopbackAddr(t)

	s, err := New(context.Background(), Options{Interface: addr.String(), DoH: "off"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer s.Close()

	if dev := s.BindDevice(); dev != "" {
		t.Errorf("BindDevice() = %q, want no device pin for a loopback address", dev)
	}
	if got := s.LocalAddr(V4); got != addr {
		t.Errorf("LocalAddr(V4) = %v, want %v", got, addr)
	}
	if f, ok := s.PinnedFamily(); !ok || f != V4 {
		t.Errorf("PinnedFamily() = %v, %v, want IPv4, true", f, ok)
	}
}

func TestPinDevice(t *testing.T) {
	_, lo := loopbackAddr(t)
	if got := pinDevice(lo); got != "" {
		t.Errorf("pinDevice(%q) = %q, want no pin for a loopback interface", lo, got)
	}

	// An interface that cannot be looked up keeps its name, so the socket
	// option reports the problem instead of the pin silently disappearing.
	const missing = "geocheck-missing0"
	if got := pinDevice(missing); got != missing {
		t.Errorf("pinDevice(%q) = %q, want the name unchanged", missing, got)
	}

	ifaces, err := net.Interfaces()
	if err != nil {
		t.Skipf("cannot list interfaces: %v", err)
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if got := pinDevice(iface.Name); got != iface.Name {
			t.Errorf("pinDevice(%q) = %q, want the device pin kept", iface.Name, got)
		}
	}
}
