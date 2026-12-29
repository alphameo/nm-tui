package models

import (
	"context"

	"github.com/alphameo/lazynet/internal/domain"
)

type SystemManager interface {
	ListNetworkDevices(ctx context.Context) ([]domain.NetworkDevice, error)
	GetConnectivityStatus(ctx context.Context) (domain.ConnectivityStatus, error)
	IsNetworkingEnabled(ctx context.Context) (bool, error)
	EnableNetworking(ctx context.Context) error
	DisableNetworking(ctx context.Context) error
	GetRadioStatus(ctx context.Context) (domain.RadioStatus, error)
	EnableWWAN(ctx context.Context) error
	DisableWWAN(ctx context.Context) error
	EnableWifi(ctx context.Context) error
	DisableWifi(ctx context.Context) error
	GetDeviceInfo(ctx context.Context, name string) (string, error)
}

type NetworksManager interface {
	ListNetworksWithRescan(ctx context.Context) ([]domain.AvailableNetwork, error)
	ListNetworks(ctx context.Context) ([]domain.AvailableNetwork, error)
	ListProfileNames(ctx context.Context) ([]string, error)
	ListProfiles(ctx context.Context) ([]domain.NetworkProfileShort, error)
	ConnectToNetwork(ctx context.Context, ssid, password string) error
	TryActivateNetwork(ctx context.Context, ssid string) error
	CreateConnectionProfile(ctx context.Context, name, ssid, password string, hidden bool) error
	CreateHotspotProfile(ctx context.Context, name string, ssid string, password string) error
	QuickHotspot(ctx context.Context) error
	DeleteProfile(ctx context.Context, name string) error
	ActivateProfile(ctx context.Context, name string) error
	DeactivateProfile(ctx context.Context, name string) error
	GetProfilePassword(ctx context.Context, name string) (string, error)
	GetProfile(ctx context.Context, name string) (domain.NetworkProfile, error)
	UpdateProfile(ctx context.Context, name string, info domain.UpdateNetworkProfile) error
}

// CaptivePortalOpener opens the captive portal login page in the default browser.
type CaptivePortalOpener interface {
	OpenCaptivePortal(ctx context.Context) error
}
