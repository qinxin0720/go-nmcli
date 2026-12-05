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

package nmcli

import (
	"context"

	"github.com/qinxin0720/go-nmcli/general"
	"github.com/qinxin0720/go-nmcli/networking"
	"github.com/qinxin0720/go-nmcli/radio"
)

// --- manager status -----------------------------------------------------------

// Status returns a snapshot of NetworkManager's global state.
func (c *Client) Status(ctx context.Context) (*StatusSnapshot, error) {
	return general.Status(ctx, c.conn)
}

// Version returns the NetworkManager daemon version string.
func (c *Client) Version(ctx context.Context) (string, error) {
	return general.Version(ctx, c.conn)
}

// VersionInfo returns the daemon version and capability numbers as exposed by
// NetworkManager's VersionInfo property.
func (c *Client) VersionInfo(ctx context.Context) ([]uint32, error) {
	return general.VersionInfo(ctx, c.conn)
}

// VersionAtLeast reports whether NetworkManager is at least major.minor.micro.
// It is useful for guarding APIs that exist only in newer daemons.
func (c *Client) VersionAtLeast(ctx context.Context, major, minor, micro uint32) (bool, error) {
	return general.VersionAtLeast(ctx, c.conn, major, minor, micro)
}

// Hostname returns the persistent hostname known to NetworkManager.
func (c *Client) Hostname(ctx context.Context) (string, error) {
	return general.Hostname(ctx, c.conn)
}

// SetHostname writes the hostname to NetworkManager's persistent settings.
func (c *Client) SetHostname(ctx context.Context, hostname string) error {
	return general.SetHostname(ctx, c.conn, hostname)
}

// CanModifySettings reports whether NetworkManager allows profile changes.
func (c *Client) CanModifySettings(ctx context.Context) (bool, error) {
	return general.CanModifySettings(ctx, c.conn)
}

// SettingsVersionID returns the Settings object version used for concurrent
// modification detection. It requires NetworkManager 1.44 or newer.
func (c *Client) SettingsVersionID(ctx context.Context) (uint64, error) {
	return general.SettingsVersionID(ctx, c.conn)
}

// --- networking and radio ------------------------------------------------------

// NetworkingEnabled reports whether networking is enabled.
func (c *Client) NetworkingEnabled(ctx context.Context) (bool, error) {
	return networking.Enabled(ctx, c.conn)
}

// SetNetworkingEnabled enables or disables networking.
func (c *Client) SetNetworkingEnabled(ctx context.Context, enabled bool) error {
	if enabled {
		return networking.On(ctx, c.conn)
	}
	return networking.Off(ctx, c.conn)
}

// Connectivity returns the last known connectivity state without re-checking.
func (c *Client) Connectivity(ctx context.Context) (Connectivity, error) {
	return networking.ConnectivityState(ctx, c.conn)
}

// CheckConnectivity triggers a new connectivity check and returns the result.
func (c *Client) CheckConnectivity(ctx context.Context) (Connectivity, error) {
	return networking.Check(ctx, c.conn)
}

// WiFiEnabled reports whether Wi-Fi is enabled.
func (c *Client) WiFiEnabled(ctx context.Context) (bool, error) {
	return radio.WiFiEnabled(ctx, c.conn)
}

// SetWiFiEnabled enables or disables Wi-Fi.
func (c *Client) SetWiFiEnabled(ctx context.Context, enabled bool) error {
	if enabled {
		return radio.WiFiOn(ctx, c.conn)
	}
	return radio.WiFiOff(ctx, c.conn)
}

// WWANEnabled reports whether mobile broadband is enabled.
func (c *Client) WWANEnabled(ctx context.Context) (bool, error) {
	return radio.WWANEnabled(ctx, c.conn)
}

// SetWWANEnabled enables or disables mobile broadband.
func (c *Client) SetWWANEnabled(ctx context.Context, enabled bool) error {
	if enabled {
		return radio.WWANOn(ctx, c.conn)
	}
	return radio.WWANOff(ctx, c.conn)
}
