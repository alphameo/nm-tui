// Package nm provides NetworkManager api
package nm

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"

	"github.com/alphameo/nm-tui/internal/domain"
	"github.com/alphameo/nm-tui/internal/infra"
)

type CLI struct{}

func NewCLI() *CLI {
	return &CLI{}
}

const CommandName = "nmcli"

const (
	KeyMgmgtNone  string = "none"
	KeyMgmtWpaPsk string = "wpa-psk"
	// Add sae if errors.
)

// run executes nmcli with the given args and returns its stdout. On failure
// the returned error wraps opErr and the underlying [*exec.ExitError].
func (n *CLI) run(ctx context.Context, opErr error, args ...string) ([]byte, error) {
	out, err := exec.CommandContext(ctx, CommandName, args...).Output()
	if err != nil {
		return nil, fmt.Errorf("%w: %w: %s", opErr, err, infra.ExtractStderr(err))
	}
	return out, nil
}

// ListNetworkDevices returns info about network devices.
func (n *CLI) ListNetworkDevices(ctx context.Context) ([]domain.NetworkDevice, error) {
	args := []string{"-t", "-f", "DEVICE,TYPE,STATE,CONNECTION", "device", "status"}
	out, err := n.run(ctx, domain.ErrListNetworkDevices, args...)
	if err != nil {
		return nil, err
	}

	var res []domain.NetworkDevice
	lines := strings.SplitSeq(string(out), "\n")
	for line := range lines {
		if line == "" {
			continue
		}

		parts := strings.Split(line, ":")
		if len(parts) < 4 {
			continue
		}

		res = append(res, domain.NetworkDevice{
			Device:     parts[0],
			Type:       parts[1],
			State:      parts[2],
			Connection: parts[3],
		})
	}
	return res, nil
}

const listNetworksFlags = "SSID,IN-USE,SECURITY,SIGNAL,BAND,RATE,DEVICE,MODE"

// ListNetworksWithRescan returns list of networks able to be connected.
func (n *CLI) ListNetworksWithRescan(ctx context.Context) ([]domain.AvailableNetwork, error) {
	args := []string{
		"-t", "-f", listNetworksFlags,
		"device", "wifi", "list", "--rescan", "yes",
	}
	out, err := n.run(ctx, domain.ErrScanNetworks, args...)
	if err != nil {
		return nil, err
	}

	return parseNetworks(string(out))
}

// ListNetworks returns cached list of networks able to be connected.
func (n *CLI) ListNetworks(ctx context.Context) ([]domain.AvailableNetwork, error) {
	args := []string{
		"-t", "-f", listNetworksFlags,
		"device", "wifi", "list",
	}
	out, err := n.run(ctx, domain.ErrListNetworks, args...)
	if err != nil {
		return nil, err
	}

	return parseNetworks(string(out))
}

func parseNetworks(networks string) ([]domain.AvailableNetwork, error) {
	var res []domain.AvailableNetwork
	var errs []error
	lines := strings.SplitSeq(networks, "\n")
	for line := range lines {
		var netErrs []error
		if line == "" {
			continue
		}

		parts := strings.Split(line, ":")
		if len(parts) < 4 {
			continue
		}

		ssid := parts[0]

		signal, err := parseSignal(parts[3])
		if err != nil {
			netErrs = append(netErrs, err)
		}

		band, err := parseBandGHz(parts[4])
		if err != nil {
			netErrs = append(netErrs, err)
		}

		rate, err := parseRateMbits(parts[5])
		if err != nil {
			netErrs = append(netErrs, err)
		}

		mode, err := parseNetworkMode(parts[7])
		if err != nil {
			netErrs = append(netErrs, err)
		}

		res = append(res, domain.AvailableNetwork{
			SSID:          ssid,
			Active:        parts[1] == "*",
			SecurityMode:  parts[2],
			Signal:        signal,
			Band:          band,
			Rate:          rate,
			LookingDevice: parts[6],
			NetworkMode:   mode,
		})
		if len(netErrs) > 0 {
			errs = append(errs, fmt.Errorf("error during parse %s: %w", ssid, errors.Join(netErrs...)))
		}
	}
	return res, errors.Join(errs...)
}

func parseSignal(token string) (int, error) {
	signal, err := strconv.Atoi(token)
	if err != nil {
		return 0, fmt.Errorf("can't convert to signal: got %q", token)
	}
	return signal, nil
}

func parseRateMbits(token string) (float64, error) {
	rate, ok := strings.CutSuffix(strings.TrimSpace(token), " Mbit/s")
	if !ok {
		return 0, fmt.Errorf("can't parse rate: got %q", token)
	}
	v, err := strconv.ParseFloat(rate, 64)
	if err != nil {
		return 0, fmt.Errorf("can't convert to rate: %w", err)
	}
	return v, nil
}

func parseBandGHz(token string) (float64, error) {
	rate, ok := strings.CutSuffix(strings.TrimSpace(token), " GHz")
	if !ok {
		return 0, fmt.Errorf("can't parse band: got %q", token)
	}
	v, err := strconv.ParseFloat(rate, 64)
	if err != nil {
		return 0, fmt.Errorf("can't convert to band: %w", err)
	}
	return v, nil
}

// ListProfiles returns saved connections.
func (n *CLI) ListProfiles(ctx context.Context) ([]domain.NetworkProfileShort, error) {
	args := []string{"-t", "-f", "UUID,NAME,STATE", "connection", "show"}
	out, err := n.run(ctx, domain.ErrListProfiles, args...)
	if err != nil {
		return nil, err
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	var res []domain.NetworkProfileShort
	lines := strings.SplitSeq(string(out), "\n")
	for line := range lines {
		if line == "" {
			continue
		}

		parts := strings.Split(line, ":")
		if len(parts) < 3 {
			continue
		}

		name := parts[1]
		if name == "lo" {
			continue
		}

		uuid := parts[0]
		var ssid string
		ssid, err = n.getProfileSSID(ctx, uuid)
		if err != nil {
			ssid = ""
		}
		wg.Add(1)
		wifi := domain.NetworkProfileShort{
			UUID:   uuid,
			Name:   name,
			SSID:   ssid,
			Active: parts[2] == "activated",
			Mode:   domain.NetworkNil,
		}
		res = append(res, wifi)
		go func(idx int) {
			defer wg.Done()
			var mode domain.NetworkMode
			mode, err = n.getProfileMode(ctx, name)
			if err != nil {
				mode = domain.NetworkNil
			}
			mu.Lock()
			defer mu.Unlock()
			res[idx].Mode = mode
		}(len(res) - 1)
	}

	wg.Wait()

	return res, nil
}

// CreateConnectionProfile creates specified connection profile.
func (n *CLI) CreateConnectionProfile(ctx context.Context, name, ssid, password string, hidden bool) error {
	hiddenStr := "no"
	if hidden {
		hiddenStr = "yes"
	}
	var keyMgmt string
	if len(password) == 0 {
		keyMgmt = KeyMgmgtNone
	} else {
		keyMgmt = KeyMgmtWpaPsk
	}
	args := []string{
		"connection", "add", "type", "wifi",
		"con-name", name,
		"ssid", ssid,
		"wifi.hidden", hiddenStr,
		"wifi-sec.key-mgmt", keyMgmt,
		"wifi-sec.psk", password,
	}
	_, err := n.run(ctx, domain.ErrCreateWifiConnection, args...)
	return err
}

// ConnectToNetwork creates network connection.
func (n *CLI) ConnectToNetwork(ctx context.Context, ssid, password string) error {
	args := []string{
		"device", "wifi", "connect", ssid,
		"password", password,
	}
	_, err := n.run(ctx, domain.ErrConnectToNetwork, args...)
	return err
}

// TryActivateNetwork connects to the network by SSID. Uses credentials from the corresponding profile if
// corresponding profile exists, or cretes profile if does not.
func (n *CLI) TryActivateNetwork(ctx context.Context, ssid string) error {
	args := []string{
		"device", "wifi", "connect", ssid,
	}
	_, err := n.run(ctx, domain.ErrTryActivateNetwork, args...)
	return err
}

// ActivateProfile activates network profile with given name: connects to network or enables hotspot.
// name can be ID or UUID.
func (n *CLI) ActivateProfile(ctx context.Context, id string) error {
	args := []string{"connection", "up", id}
	_, err := n.run(ctx, domain.ErrActivateProfile, args...)
	return err
}

// DeactivateProfile deactivates network profile with given name: disconnects to network or disnables hotspot.
// name can be ID or UUID.
func (n *CLI) DeactivateProfile(ctx context.Context, id string) error {
	args := []string{"connection", "down", id}
	_, err := n.run(ctx, domain.ErrDeactivateProfile, args...)
	return err
}

// ListProfileNames returns names of saved connections.
func (n *CLI) ListProfileNames(ctx context.Context) ([]string, error) {
	args := []string{"-t", "-f", "NAME", "connection", "show"}
	out, err := n.run(ctx, domain.ErrListProfileNames, args...)
	if err != nil {
		return nil, err
	}
	return strings.Split(string(out), "\n"), nil
}

// GetProfilePassword gives password of saved network profile with given name.
// name can be ID or UUID.
func (n *CLI) GetProfilePassword(ctx context.Context, id string) (string, error) {
	args := []string{
		"-s", "-m", "tabular",
		"-t", "-f", "802-11-wireless-security.psk",
		"connection", "show", id,
	}
	out, err := n.run(ctx, domain.ErrGetProfilePassword, args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (n *CLI) getProfileSSID(ctx context.Context, id string) (string, error) {
	args := []string{
		"-m", "tabular",
		"-t", "-f", "802-11-wireless.ssid",
		"connection", "show", id,
	}
	out, err := n.run(ctx, fmt.Errorf("%w: ssid", domain.ErrGetProfileProperty), args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (n *CLI) getProfileID(ctx context.Context, uuid string) (string, error) {
	args := []string{
		"-m", "tabular",
		"-t", "-f", "connection.id",
		"connection", "show", uuid,
	}
	out, err := n.run(ctx, fmt.Errorf("%w: ssid", domain.ErrGetProfileProperty), args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (n *CLI) getProfileUUID(ctx context.Context, id string) (string, error) {
	args := []string{
		"-m", "tabular",
		"-t", "-f", "connection.uuid",
		"connection", "show", id,
	}
	out, err := n.run(ctx, fmt.Errorf("%w: ssid", domain.ErrGetProfileProperty), args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (n *CLI) getProfileAutoconn(ctx context.Context, id string) (bool, error) {
	args := []string{
		"-m", "tabular",
		"-t", "-f", "connection.autoconnect",
		"connection", "show", id,
	}
	out, err := n.run(ctx, fmt.Errorf("%w: autoconnection", domain.ErrGetProfileProperty), args...)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) == "yes", nil
}

func (n *CLI) getProfileHidden(ctx context.Context, id string) (bool, error) {
	args := []string{
		"-m", "tabular",
		"-t", "-f", "802-11-wireless.hidden",
		"connection", "show", id,
	}
	out, err := n.run(ctx, fmt.Errorf("%w: autoconnection", domain.ErrGetProfileProperty), args...)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) == "yes", nil
}

func (n *CLI) getProfileAutoconnPriority(ctx context.Context, id string) (int, error) {
	args := []string{
		"-m", "tabular",
		"-t", "-f", "connection.autoconnect-priority",
		"connection", "show", id,
	}
	out, err := n.run(ctx, fmt.Errorf("%w: autoconnection priority", domain.ErrGetProfileProperty), args...)
	if err != nil {
		return 0, err
	}
	autoconnectResp := strings.TrimSpace(string(out))
	autoconnectPriority, err := strconv.Atoi(autoconnectResp)
	if err != nil {
		return 0, fmt.Errorf("%w: autoconnection priority: %w", domain.ErrGetProfileProperty, err)
	}
	return autoconnectPriority, nil
}

func (n *CLI) getProfileActive(ctx context.Context, id string) (bool, error) {
	args := []string{
		"-m", "tabular",
		"-t", "-f", "GENERAL.STATE",
		"connection", "show", id,
	}
	out, err := n.run(ctx, fmt.Errorf("%w: is active", domain.ErrGetProfileProperty), args...)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) == "activated", nil
}

func (n *CLI) getProfileMode(ctx context.Context, id string) (domain.NetworkMode, error) {
	args := []string{
		"-m", "tabular",
		"-t", "-f", "802-11-wireless.mode",
		"connection", "show", id,
	}
	out, err := n.run(ctx, fmt.Errorf("%w: mode", domain.ErrGetProfileProperty), args...)
	if err != nil {
		return domain.NetworkNil, err
	}
	res := strings.TrimSpace(string(out))
	mode, err := parseNetworkMode(res)
	if err != nil {
		return domain.NetworkNil, fmt.Errorf("%w: mode: %w", domain.ErrGetProfileProperty, err)
	}
	return mode, nil
}

func parseNetworkMode(mode string) (domain.NetworkMode, error) {
	var res domain.NetworkMode
	switch strings.ToLower(mode) {
	case "infrastructure", "infra":
		res = domain.NetworkInfra
	case "ap":
		res = domain.NetworkAccessPoint
	case "adhoc":
		res = domain.NetworkAdHoc
	case "mesh":
		res = domain.NetworkMesh
	}

	if res == domain.NetworkNil {
		return domain.NetworkNil, fmt.Errorf("can't parse network mode: got %q", mode)
	}
	return res, nil
}

// setFetchResult stores a fetched field into dst under mu, collecting any error.
func setFetchResult[T any](mu *sync.Mutex, errs *[]error, dst *T, value T, err error) {
	mu.Lock()
	defer mu.Unlock()
	if err != nil {
		*errs = append(*errs, err)
	}
	*dst = value
}

// GetProfile gives information about saved network with given name.
// name can be ID or UUID.
//
//nolint:funlen // close undevidable operations
func (n *CLI) GetProfile(ctx context.Context, id string) (domain.NetworkProfile, error) {
	var errs []error
	info := domain.NetworkProfile{}
	var wg sync.WaitGroup
	var mu sync.Mutex

	wg.Add(9)

	go func() {
		defer wg.Done()
		ssid, err := n.getProfileSSID(ctx, id)
		setFetchResult(&mu, &errs, &info.SSID, ssid, err)
	}()

	go func() {
		defer wg.Done()
		uuid, err := n.getProfileUUID(ctx, id)
		setFetchResult(&mu, &errs, &info.UUID, uuid, err)
	}()

	go func() {
		defer wg.Done()
		uuid, err := n.getProfileID(ctx, id)
		setFetchResult(&mu, &errs, &info.Name, uuid, err)
	}()
	go func() {
		defer wg.Done()
		password, err := n.GetProfilePassword(ctx, id)
		setFetchResult(&mu, &errs, &info.Password, password, err)
	}()

	go func() {
		defer wg.Done()
		autoconnect, err := n.getProfileAutoconn(ctx, id)
		setFetchResult(&mu, &errs, &info.Autoconnect, autoconnect, err)
	}()

	go func() {
		defer wg.Done()
		autoconnectPriority, err := n.getProfileAutoconnPriority(ctx, id)
		setFetchResult(&mu, &errs, &info.AutoconnectPriority, autoconnectPriority, err)
	}()

	go func() {
		defer wg.Done()
		activated, err := n.getProfileActive(ctx, id)
		setFetchResult(&mu, &errs, &info.Active, activated, err)
	}()

	go func() {
		defer wg.Done()
		mode, err := n.getProfileMode(ctx, id)
		setFetchResult(&mu, &errs, &info.Mode, mode, err)
	}()

	go func() {
		defer wg.Done()
		hidden, err := n.getProfileHidden(ctx, id)
		setFetchResult(&mu, &errs, &info.Hidden, hidden, err)
	}()

	wg.Wait()

	if len(errs) != 0 {
		sb := strings.Builder{}
		for i, err := range errs {
			sb.WriteString(err.Error())
			if i != 0 {
				sb.WriteString("\n")
			}
		}
		bigErrStr := sb.String()
		return domain.NetworkProfile{}, fmt.Errorf("%w for %s: %s", domain.ErrGetProfile, id, bigErrStr)
	}

	return info, nil
}

// UpdateProfile updates information about wifi-network with given name.
// name can be ID or UUID.
func (n *CLI) UpdateProfile(ctx context.Context, id string, info domain.UpdateNetworkProfile) error {
	var keyMgmgt string
	if len(info.Password) == 0 {
		keyMgmgt = KeyMgmgtNone
	} else {
		keyMgmgt = KeyMgmtWpaPsk
	}
	var autoconnect string
	if info.Autoconnect {
		autoconnect = "yes"
	} else {
		autoconnect = "no"
	}
	args := []string{
		"connection", "modify", id,
		"connection.id", info.Name,
		"802-11-wireless-security.key-mgmt", keyMgmgt,
		"802-11-wireless-security.psk", info.Password,
		"connection.autoconnect", autoconnect,
		"connection.autoconnect-priority", strconv.Itoa(info.AutoconnectPriority),
	}
	_, err := n.run(ctx, domain.ErrUpdateProfile, args...)
	return err
}

// DeleteProfile removes network profile with given name from saved connections.
// name can be ID or UUID.
func (n *CLI) DeleteProfile(ctx context.Context, id string) error {
	args := []string{"connection", "delete", id}
	_, err := n.run(ctx, domain.ErrDeleteProfile, args...)
	return err
}

func (n *CLI) GetWifiStatus(ctx context.Context) (bool, error) {
	args := []string{"radio", "wifi"}
	out, err := n.run(ctx, domain.ErrGetWifiStatus, args...)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) == "enabled", nil
}

func (n *CLI) GetWWANStatus(ctx context.Context) (bool, error) {
	args := []string{"radio", "wwan"}
	out, err := n.run(ctx, domain.ErrGetWWANStatus, args...)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) == "enabled", nil
}

// GetRadioStatus returns status of Wi-Fi and Wireless Wide Area Network on device.
func (n *CLI) GetRadioStatus(ctx context.Context) (domain.RadioStatus, error) {
	var errs []error
	wifi, err := n.GetWifiStatus(ctx)
	if err != nil {
		errs = append(errs, err)
	}
	wwan, err := n.GetWWANStatus(ctx)
	if err != nil {
		errs = append(errs, err)
	}

	if len(errs) != 0 {
		sb := strings.Builder{}
		for i, err := range errs {
			sb.WriteString(err.Error())
			if i != 0 {
				sb.WriteString("\n")
			}
		}
		bigErrStr := sb.String()
		return domain.RadioStatus{}, fmt.Errorf("%w: %s", domain.ErrGetRadioStatus, bigErrStr)
	}

	return domain.RadioStatus{
		EnabledWifi: wifi,
		EnabledWWAN: wwan,
	}, nil
}

// EnableWifi enables Wi-Fi on device.
func (n *CLI) EnableWifi(ctx context.Context) error {
	args := []string{"radio", "wifi", "on"}
	_, err := n.run(ctx, domain.ErrEnableWifi, args...)
	return err
}

// DisableWifi disables Wi-Fi on device.
func (n *CLI) DisableWifi(ctx context.Context) error {
	args := []string{"radio", "wifi", "off"}
	_, err := n.run(ctx, domain.ErrDisableWifi, args...)
	return err
}

// EnableWWAN enables Wireless Wide Area Network on device.
func (n *CLI) EnableWWAN(ctx context.Context) error {
	args := []string{"radio", "wwan", "on"}
	_, err := n.run(ctx, domain.ErrEnableWWAN, args...)
	return err
}

// DisableWWAN disables Wireless Wide Area Network on device.
func (n *CLI) DisableWWAN(ctx context.Context) error {
	args := []string{"radio", "wwan", "off"}
	_, err := n.run(ctx, domain.ErrDisableWWAN, args...)
	return err
}

// IsNetworkingEnabled returns networking status.
func (n *CLI) IsNetworkingEnabled(ctx context.Context) (bool, error) {
	args := []string{"networking"}
	out, err := n.run(ctx, domain.ErrIsNetworkingEnabled, args...)
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(string(out)) == "enabled", nil
}

// EnableNetworking enables all networking on device.
func (n *CLI) EnableNetworking(ctx context.Context) error {
	args := []string{"networking", "on"}
	_, err := n.run(ctx, domain.ErrEnableNetworking, args...)
	return err
}

// DisableNetworking disables all networking on device.
func (n *CLI) DisableNetworking(ctx context.Context) error {
	args := []string{"networking", "off"}
	_, err := n.run(ctx, domain.ErrDisableNetworking, args...)
	return err
}

// GetConnectivityStatus returns connectivity status of device.
func (n *CLI) GetConnectivityStatus(ctx context.Context) (domain.ConnectivityStatus, error) {
	args := []string{"networking", "connectivity", "check"}
	out, err := n.run(ctx, domain.ErrGetConnectivityStatus, args...)
	if err != nil {
		return domain.ConnectivityNil, err
	}
	res := strings.TrimSpace(string(out))
	var mode domain.ConnectivityStatus
	switch res {
	case "none":
		mode = domain.ConnectivityNone
	case "portal":
		mode = domain.ConnectivityPortal
	case "limited":
		mode = domain.ConnectivityLimited
	case "full":
		mode = domain.ConnectivityFull
	case "unknown":
		mode = domain.ConnectivityUnknown
	}
	if mode == domain.ConnectivityNil {
		return domain.ConnectivityNil, fmt.Errorf("%w: got %s", domain.ErrParseConnectivity, res)
	}
	return mode, nil
}

// CreateHotspotProfile creates new hotspot profile.
func (n *CLI) CreateHotspotProfile(ctx context.Context, name string, ssid string, password string) error {
	args := []string{
		"device", "wifi", "hotspot",
		"con-name", name,
		"ssid", ssid,
		"password", password,
	}
	_, err := n.run(ctx, domain.ErrCreateHotspotProfile, args...)
	return err
}

// QuickHotspot activates hotspot, silently creating it's profile if not present.
func (n *CLI) QuickHotspot(ctx context.Context) error {
	args := []string{"device", "wifi", "hotspot"}
	_, err := n.run(ctx, domain.ErrQuickHotspot, args...)
	return err
}

// GetDeviceInfo returns string with device info from cli tool.
func (n *CLI) GetDeviceInfo(ctx context.Context, name string) (string, error) {
	args := []string{"device", "show", name}
	out, err := n.run(ctx, domain.ErrGetDeviceInfo, args...)
	if err != nil {
		return "", err
	}
	return string(out), nil
}
