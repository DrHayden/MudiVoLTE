package main

import "testing"

func TestIPv6IMSAddress(t *testing.T) {
	ip := imsAddress("32.1.13.184.0.0.0.0.0.0.0.0.0.0.0.1")

	if ip == nil || ip.String() != "2001:db8::1" {
		t.Fatalf("Unexpected IPv6 address: %v", ip)
	}
}

func TestIPv6CGPADDR(t *testing.T) {
	reply := `+CGPADDR: 2,"2001:db8::1"`

	ip := parseCGPADDR(reply, 2)

	if ip == nil || ip.String() != "2001:db8::1" {
		t.Fatalf("Unexpected IMS address: %v", ip)
	}
}
