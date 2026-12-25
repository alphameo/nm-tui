package domain

import (
	"errors"
	"fmt"
)

var (
	ErrOpenCaptivePortal   = errors.New("failed to open captive portal")
	ErrGetGatewayIP        = errors.New("failed to get gateway ip")
	ErrUnsupportedPlatform = errors.New("unsupported platform")
)

var (
	ErrListNetworkDevices = errors.New("failed to list network devices")

	ErrGetConnectivityStatus = errors.New("failed to get connectivity status")
	ErrParseConnectivity     = errors.New("failed to parse connectivity status")

	ErrIsNetworkingEnabled = errors.New("failed to recognize is networking enabled")
	ErrEnableNetworking    = errors.New("failed to enable networking")
	ErrDisableNetworking   = errors.New("failed to disable networking")

	ErrGetRadioStatus = errors.New("failed to get radio status")

	ErrGetWifiStatus = errors.New("failed to get wifi radio status")
	ErrEnableWifi    = errors.New("failed to enable wifi radio")
	ErrDisableWifi   = errors.New("failed to disable wifi radio")

	ErrGetWWANStatus = errors.New("failed to get wwan radio status")
	ErrEnableWWAN    = errors.New("failed to enable wwan radio")
	ErrDisableWWAN   = errors.New("failed to disable wwan radio")

	ErrGetDeviceInfo = errors.New("failed to get device info")
)

var (
	ErrCreateWifiConnection = errors.New("failed to create wifi connection")

	ErrScanNetworks       = errors.New("failed to list networks with rescan")
	ErrListNetworks       = errors.New("failed to list networks")
	ErrConnectToNetwork   = errors.New("failed to connect to network")
	ErrTryActivateNetwork = errors.New("failed to activate network")

	ErrListProfiles    = errors.New("failed to list network profiles")
	ErrActivateProfile = errors.New("failed connecting to saved wifi network")

	ErrDeactivateProfile = errors.New("failed disconnecting from wifi network")

	ErrListProfileNames   = errors.New("failed retrieving network profiles names")
	ErrGetProfile         = errors.New("failed retrieving network profile information")
	ErrGetProfileProperty = errors.New("failed retrieving network profile property")
	ErrGetProfilePassword = fmt.Errorf("%w: password", ErrGetProfileProperty)

	ErrUpdateProfile = errors.New("failed modifying wifi network information")

	ErrDeleteProfile = errors.New("failed deleting wifi connection")

	ErrCreateHotspotProfile = errors.New("failed to create hotspot profile")
	ErrQuickHotspot         = errors.New("failed enabling quick hotspot")
)
