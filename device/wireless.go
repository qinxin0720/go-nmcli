// Copyright 2026 The go-nmcli Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package device

import (
	"context"
	"fmt"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/connection"
	"github.com/qinxin0720/go-nmcli/core"
)

// WirelessDevice adds Wi-Fi specific operations to Device.
type WirelessDevice struct {
	*Device
}

// AccessPoint is a Wi-Fi access point object.
type AccessPoint struct {
	c    *Conn
	Path dbus.ObjectPath
}

// AccessPoint returns a handle for an existing AP path.
func NewAccessPoint(c *core.Conn, path dbus.ObjectPath) *AccessPoint {
	return &AccessPoint{c: c, Path: path}
}

// Disconnect disconnects the wireless device from its current network.
func (w *WirelessDevice) Disconnect(ctx context.Context) error {
	return w.Device.Disconnect(ctx)
}

// Scan requests a scan on the wireless device.  options may contain the
// "ssids" key with a value of type "aay" to scan for specific networks.
func (w *WirelessDevice) Scan(ctx context.Context, options map[string]dbus.Variant) error {
	if options == nil {
		options = map[string]dbus.Variant{}
	}
	err := w.c.ObjectAt(w.Path).CallWithContext(ctx, dbusWirelessInterface+".RequestScan", 0, options).Store()
	return wrapDBusError("Device.Wireless.RequestScan", w.Path, err)
}

// ScanOptions customises a Wi-Fi scan request.
type ScanOptions struct {
	// SSIDs restricts the scan to these network names, matching
	// "nmcli device wifi rescan ssid ...". Empty scans for all networks.
	SSIDs []string
}

// ScanWith requests a scan using typed options. Scan remains available for raw
// D-Bus scan arguments.
func (w *WirelessDevice) ScanWith(ctx context.Context, opts ScanOptions) error {
	return w.Scan(ctx, scanRequestOptions(opts))
}

// scanRequestOptions converts typed options into NM's RequestScan argument.
// Empty options return nil, which Scan turns into an empty dictionary.
func scanRequestOptions(opts ScanOptions) map[string]dbus.Variant {
	if len(opts.SSIDs) == 0 {
		return nil
	}
	ssids := make([][]byte, 0, len(opts.SSIDs))
	for _, ssid := range opts.SSIDs {
		ssids = append(ssids, []byte(ssid))
	}
	return map[string]dbus.Variant{"ssids": dbus.MakeVariant(ssids)}
}

// AccessPoints returns all visible access points, including hidden ones.
func (w *WirelessDevice) AccessPoints(ctx context.Context) ([]*AccessPoint, error) {
	var paths []dbus.ObjectPath
	err := w.c.ObjectAt(w.Path).CallWithContext(ctx, dbusWirelessInterface+".GetAllAccessPoints", 0).Store(&paths)
	if err != nil {
		return nil, wrapDBusError("Device.Wireless.GetAllAccessPoints", w.Path, err)
	}
	out := make([]*AccessPoint, 0, len(paths))
	for _, p := range paths {
		out = append(out, NewAccessPoint(w.c, p))
	}
	return out, nil
}

// AccessPointBySSID returns the strongest visible access point with ssid.
func (w *WirelessDevice) AccessPointBySSID(ctx context.Context, ssid string) (*AccessPoint, error) {
	aps, err := w.AccessPoints(ctx)
	if err != nil {
		return nil, err
	}
	var best *AccessPoint
	var bestStrength uint8
	for _, ap := range aps {
		got, err := ap.SSID(ctx)
		if err != nil || got != ssid {
			continue
		}
		strength, err := ap.Strength(ctx)
		if err != nil {
			strength = 0
		}
		if best == nil || strength > bestStrength {
			best = ap
			bestStrength = strength
		}
	}
	if best == nil {
		return nil, fmt.Errorf("%w: access point %q not found", ErrNotFound, ssid)
	}
	return best, nil
}

// ActiveAccessPoint returns the AP currently in use, if any.
func (w *WirelessDevice) ActiveAccessPoint(ctx context.Context) (*AccessPoint, error) {
	p, err := getProperty(ctx, w.c, w.Path, dbusWirelessInterface, "ActiveAccessPoint")
	if err != nil {
		return nil, err
	}
	path, err := variantAs[dbus.ObjectPath](p)
	if err != nil {
		return nil, err
	}
	if path == "" || path == noObject {
		return nil, ErrNotFound
	}
	return NewAccessPoint(w.c, path), nil
}

// LastScan returns the CLOCK_BOOTTIME timestamp in milliseconds of the last
// completed scan, or -1 if the device never scanned.
func (w *WirelessDevice) LastScan(ctx context.Context) (int64, error) {
	p, err := getProperty(ctx, w.c, w.Path, dbusWirelessInterface, "LastScan")
	if err != nil {
		return -1, err
	}
	return variantAs[int64](p)
}

// Connect connects to an SSID, creating and activating a profile as needed.
func (w *WirelessDevice) Connect(ctx context.Context, ssid, password string, opts ...SettingOption) (*ActiveConnection, error) {
	ifname, err := w.Interface(ctx)
	if err != nil {
		return nil, err
	}
	all := append([]SettingOption{WithInterface(ifname)}, opts...)
	settings := NewWiFiConnection(ssid, ssid, password, all...)
	connectionPath, _, err := connection.AddAndActivateConnection(ctx, w.c, settings, w.Path, noObject)
	if err != nil {
		return nil, err
	}
	return connection.WaitForActivation(ctx, w.c, connectionPath, 0)
}

// ConnectToAP connects to a specific access point from the scan list.
func (w *WirelessDevice) ConnectToAP(ctx context.Context, ap *AccessPoint, password string, opts ...SettingOption) (*ActiveConnection, error) {
	ssid, err := ap.SSID(ctx)
	if err != nil {
		return nil, err
	}
	ifname, err := w.Interface(ctx)
	if err != nil {
		return nil, err
	}
	all := append([]SettingOption{WithInterface(ifname)}, opts...)
	settings := NewWiFiConnection(ssid, ssid, password, all...)
	connectionPath, _, err := connection.AddAndActivateConnection(ctx, w.c, settings, w.Path, ap.Path)
	if err != nil {
		return nil, err
	}
	return connection.WaitForActivation(ctx, w.c, connectionPath, 0)
}

// ShowPassword returns the Wi-Fi password of the connection currently active
// on the device, like "nmcli device wifi show-password". WPA-PSK, WEP keys and
// 802.1X passwords are supported. It fails with ErrNotFound when the device is
// not connected and with ErrNoSecrets when NetworkManager does not expose one.
func (w *WirelessDevice) ShowPassword(ctx context.Context) (string, error) {
	active, err := w.CurrentConnection(ctx)
	if err != nil {
		return "", err
	}
	profilePath, err := active.Profile(ctx)
	if err != nil {
		return "", err
	}
	if profilePath == "" || profilePath == noObject {
		return "", fmt.Errorf("%w: active connection has no profile", ErrNotFound)
	}
	return connection.NewConnection(w.c, profilePath).WiFiPassword(ctx)
}

// StartHotspot creates and activates an AP-mode profile with IPv4 sharing.
func (w *WirelessDevice) StartHotspot(ctx context.Context, ssid, password string, opts ...SettingOption) (*ActiveConnection, error) {
	ifname, err := w.Interface(ctx)
	if err != nil {
		return nil, err
	}
	settings := NewHotspot("nmcli-hotspot-"+ssid, ssid, password, ifname, opts...)
	connectionPath, _, err := connection.AddAndActivateConnection(ctx, w.c, settings, w.Path, noObject)
	if err != nil {
		return nil, err
	}
	return connection.WaitForActivation(ctx, w.c, connectionPath, 0)
}

// AccessPoint properties.

func (ap *AccessPoint) Properties(ctx context.Context) (map[string]any, error) {
	return getProperties(ctx, ap.c, ap.Path, dbusAccessPointInterface)
}

// SSID returns the network name.  NM exposes it as D-Bus type "ay".
func (ap *AccessPoint) SSID(ctx context.Context) (string, error) {
	p, err := getProperty(ctx, ap.c, ap.Path, dbusAccessPointInterface, "Ssid")
	if err != nil {
		return "", err
	}
	b, err := variantAs[[]byte](p)
	return string(b), err
}

// BSSID returns the hardware address of the access point.
func (ap *AccessPoint) BSSID(ctx context.Context) (string, error) {
	p, err := getProperty(ctx, ap.c, ap.Path, dbusAccessPointInterface, "HwAddress")
	if err != nil {
		return "", err
	}
	return variantAs[string](p)
}

// Strength returns the signal quality in percent.
func (ap *AccessPoint) Strength(ctx context.Context) (uint8, error) {
	p, err := getProperty(ctx, ap.c, ap.Path, dbusAccessPointInterface, "Strength")
	if err != nil {
		return 0, err
	}
	return variantAs[uint8](p)
}

// Frequency returns the channel frequency in MHz.
func (ap *AccessPoint) Frequency(ctx context.Context) (uint32, error) {
	p, err := getProperty(ctx, ap.c, ap.Path, dbusAccessPointInterface, "Frequency")
	if err != nil {
		return 0, err
	}
	return variantAs[uint32](p)
}

// Mode returns the AP operating mode.
func (ap *AccessPoint) Mode(ctx context.Context) (WiFiMode, error) {
	p, err := getProperty(ctx, ap.c, ap.Path, dbusAccessPointInterface, "Mode")
	if err != nil {
		return WiFiModeUnknown, err
	}
	v, err := variantAs[uint32](p)
	return WiFiMode(v), err
}

// Flags returns the raw AP flags.
func (ap *AccessPoint) Flags(ctx context.Context) (ApFlags, error) {
	p, err := getProperty(ctx, ap.c, ap.Path, dbusAccessPointInterface, "Flags")
	if err != nil {
		return ApFlagNone, err
	}
	v, err := variantAs[uint32](p)
	return ApFlags(v), err
}

// SecurityFlags returns the raw WPA/RSN security flags.
func (ap *AccessPoint) SecurityFlags(ctx context.Context) (ApSecurityFlags, error) {
	p, err := getProperty(ctx, ap.c, ap.Path, dbusAccessPointInterface, "RsnFlags")
	if err != nil {
		return ApSecNone, err
	}
	rsn, err := variantAs[uint32](p)
	if err != nil {
		return ApSecNone, err
	}
	wpaP, err := getProperty(ctx, ap.c, ap.Path, dbusAccessPointInterface, "WpaFlags")
	if err != nil {
		return ApSecNone, err
	}
	wpa, err := variantAs[uint32](wpaP)
	if err != nil {
		return ApSecNone, err
	}
	return ApSecurityFlags(rsn | wpa), nil
}
