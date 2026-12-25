package infra

import (
	"context"
	"errors"
	"fmt"
)

type AvailableNetwork struct {
	SSID          string
	Active        bool
	SecurityMode  string
	Signal        int
	Band          float64
	Rate          float64
	LookingDevice string
	NetworkMode   NetworkMode
}

type NetworkProfileShort struct {
	Name   string
	UUID   string
	SSID   string
	Active bool
	Mode   NetworkMode
}

type NetworkMode int

const (
	NetworkNil NetworkMode = iota
	NetworkAccessPoint
	NetworkInfra
	NetworkMesh
	NetworkAdHoc
)

func (m NetworkMode) String() string {
	switch m {
	case NetworkAccessPoint:
		return "Access Point"
	case NetworkInfra:
		return "Infrastructure"
	case NetworkMesh:
		return "Mesh"
	case NetworkAdHoc:
		return "AdHoc"
	default:
		return "Undefined"
	}
}

type NetworkProfile struct {
	Name                string
	SSID                string
	Password            string
	Active              bool
	Autoconnect         bool
	AutoconnectPriority int
	Mode                NetworkMode
	Hidden              bool
	UUID                string
}

type UpdateNetworkProfile struct {
	Name                string
	Password            string
	Autoconnect         bool
	AutoconnectPriority int
}

type RadioStatus struct {
	EnabledWifi bool
	EnabledWWAN bool
}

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

type NetworksManager interface {
	ListNetworksWithRescan(ctx context.Context) ([]AvailableNetwork, error)
	ListNetworks(ctx context.Context) ([]AvailableNetwork, error)
	ListProfileNames(ctx context.Context) ([]string, error)
	ListProfiles(ctx context.Context) ([]NetworkProfileShort, error)
	ConnectToNetwork(ctx context.Context, ssid, password string) error
	TryActivateNetwork(ctx context.Context, ssid string) error
	CreateConnectionProfile(ctx context.Context, name, ssid, password string, hidden bool) error
	CreateHotspotProfile(ctx context.Context, name string, ssid string, password string) error
	QuickHotspot(ctx context.Context) error
	DeleteProfile(ctx context.Context, name string) error
	ActivateProfile(ctx context.Context, name string) error
	DeactivateProfile(ctx context.Context, name string) error
	GetProfilePassword(ctx context.Context, name string) (string, error)
	GetProfile(ctx context.Context, name string) (NetworkProfile, error)
	UpdateProfile(ctx context.Context, name string, info UpdateNetworkProfile) error
}
