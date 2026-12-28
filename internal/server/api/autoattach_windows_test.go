//go:build windows

package api

import (
	"net/netip"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func TestUsbipAttachABISizes(t *testing.T) {
	require.Equal(t, uintptr(1120), unsafe.Sizeof(attachIOCTL{}),
		"usbip-win2 0.9.8.0 plugin_hardware ABI changed")
}

// A host name here is resolved by the driver, which tries ::1 first. Against a
// server that listens on 127.0.0.1 only, that costs about two seconds for every
// attached device.
func TestNativeAttachNamesTheIPv4LoopbackAddress(t *testing.T) {
	data := newAttachIOCTL("1-1", "3241")

	host := windows.ByteSliceToString(data.Host[:])
	addr, err := netip.ParseAddr(host)
	require.NoError(t, err, "attach host must be an address, not a name: %q", host)
	require.True(t, addr.Is4() && addr.IsLoopback(), "unexpected attach host %q", host)

	require.Equal(t, "1-1", windows.ByteSliceToString(data.BusID[:]))
	require.Equal(t, "3241", windows.ByteSliceToString(data.Service[:]))
	require.Equal(t, uint32(1120), data.Size)
}

// The driver matches its pending attach attempts by host, service and bus ID.
// Earlier builds attached to "localhost", so an attach to another host leaves
// their attempts running, and each device they name is imported twice.
func TestAttachEndsTheAttemptsOfBuildsThatUsedLocalhost(t *testing.T) {
	require.Equal(t, uintptr(1104), unsafe.Sizeof(stopAttachIOCTL{}),
		"usbip-win2 0.9.8.0 stop_attach_attempts ABI changed")
	require.Equal(t, uintptr(1100), unsafe.Offsetof(stopAttachIOCTL{}.Count))
	require.Equal(t, uint32(0x22E014), uint32(ioctlStopAttach))

	stop := newStopFormerAttachIOCTL("1-1", "3241")
	attach := newAttachIOCTL("1-1", "3241")
	require.Equal(t, uint32(1104), stop.Size)
	require.Equal(t, "localhost", windows.ByteSliceToString(stop.Host[:]))
	require.NotEqual(t, attach.Host, stop.Host)
	require.Equal(t, attach.BusID, stop.BusID)
	require.Equal(t, attach.Service, stop.Service)
}

func TestNativeAutoAttachResultCarriesExactPort(t *testing.T) {
	got := AutoAttachResult{
		USBIPPort: 7,
	}

	require.Equal(t, int32(7), got.USBIPPort)
	require.Empty(t, got.USBIPOwnerSerial)
}
