package criterio

import (
	"errors"
	"net"
	"regexp"
	"strconv"
	"strings"
)

// Errors returned by the network validators. Match them with errors.Is.
var (
	ErrNetIP       = errors.New("must be a valid IP address")
	ErrNetIPv4     = errors.New("must be a valid IPv4 address")
	ErrNetIPv6     = errors.New("must be a valid IPv6 address")
	ErrNetCIDR     = errors.New("must be valid CIDR notation")
	ErrNetHostname = errors.New("must be a valid hostname")
	ErrNetPort     = errors.New("must be a valid port number (1-65535)")
)

// Default regex patterns used by network validators.
// These can be modified to change validation behavior globally.
//
// WARNING: Modifying these affects all validations application-wide.
// Concurrent modification is not thread-safe. If you need to customize
// patterns, do so at program initialization before any validation occurs.
var (
	HostnameRegex = regexp.MustCompile(`^([a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.)*[a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?$`)
)

// NetIP validates that a string is a valid IP address (IPv4 or IPv6).
func NetIP(val string) error {
	if net.ParseIP(val) == nil {
		return ErrNetIP
	}
	return nil
}

// NetIPv4 validates that a string is a valid IPv4 address.
func NetIPv4(val string) error {
	ip := net.ParseIP(val)
	if ip == nil || ip.To4() == nil {
		return ErrNetIPv4
	}
	return nil
}

// NetIPv6 validates that a string is a valid IPv6 address.
func NetIPv6(val string) error {
	ip := net.ParseIP(val)
	if ip == nil || ip.To4() != nil {
		return ErrNetIPv6
	}
	return nil
}

// NetCIDR validates that a string is valid CIDR notation.
func NetCIDR(val string) error {
	_, _, err := net.ParseCIDR(val)
	if err != nil {
		return ErrNetCIDR
	}
	return nil
}

// NetHost validates that a string is a valid hostname.
// Uses HostnameRegex which can be modified to change validation globally.
func NetHost(val string) error {
	if len(val) > 253 {
		return ErrNetHostname
	}
	if !HostnameRegex.MatchString(val) {
		return ErrNetHostname
	}
	// Check each label length
	for _, label := range strings.Split(val, ".") {
		if len(label) > 63 {
			return ErrNetHostname
		}
	}
	return nil
}

// NetPort validates that an integer is a valid port number (1-65535).
func NetPort(val int) error {
	if val < 1 || val > 65535 {
		return ErrNetPort
	}
	return nil
}

// NetPortStr validates that a string represents a valid port number (1-65535).
func NetPortStr(val string) error {
	port, err := strconv.Atoi(val)
	if err != nil || port < 1 || port > 65535 {
		return ErrNetPort
	}
	return nil
}
