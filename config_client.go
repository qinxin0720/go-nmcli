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

	"github.com/qinxin0720/go-nmcli/connection"
)

// AddEthernet creates and stores an Ethernet profile.
func (c *Client) AddEthernet(ctx context.Context, cfg EthernetConfig) (*Connection, error) {
	return connection.Add(ctx, c.conn, cfg.Settings())
}

// AddWiFi creates and stores a Wi-Fi profile.
func (c *Client) AddWiFi(ctx context.Context, cfg WiFiConfig) (*Connection, error) {
	return connection.Add(ctx, c.conn, cfg.Settings())
}

// AddBridge creates and stores a bridge profile. It does not activate the
// bridge; use Client.CreateBridge to create and activate it in one step.
func (c *Client) AddBridge(ctx context.Context, cfg BridgeConfig) (*Connection, error) {
	return connection.Add(ctx, c.conn, cfg.Settings())
}

// AddVLAN creates and stores a VLAN profile. It does not activate the
// interface; use Client.CreateVLAN to create and activate it in one step.
func (c *Client) AddVLAN(ctx context.Context, cfg VLANConfig) (*Connection, error) {
	return connection.Add(ctx, c.conn, cfg.Settings())
}

// AddBond creates and stores a bond profile. It does not activate the bond;
// use Client.CreateBond to create and activate it in one step.
func (c *Client) AddBond(ctx context.Context, cfg BondConfig) (*Connection, error) {
	return connection.Add(ctx, c.conn, cfg.Settings())
}

// AddBondPort creates and stores a bond port profile. It does not activate
// the port; use Bond.AddPort on a live bond handle for the full
// deactivate/rewrite/reactivate flow.
func (c *Client) AddBondPort(ctx context.Context, cfg BondPortConfig) (*Connection, error) {
	return connection.Add(ctx, c.conn, cfg.Settings())
}

// AddVXLAN creates and stores a VXLAN profile. It does not activate the
// interface; use Client.CreateVXLAN to create and activate it in one step.
func (c *Client) AddVXLAN(ctx context.Context, cfg VXLANConfig) (*Connection, error) {
	return connection.Add(ctx, c.conn, cfg.Settings())
}

// AddIPTunnel creates and stores an IP tunnel profile.
func (c *Client) AddIPTunnel(ctx context.Context, cfg IPTunnelConfig) (*Connection, error) {
	return connection.Add(ctx, c.conn, cfg.Settings())
}

// AddWiFiP2P creates and stores a Wi-Fi P2P profile.
func (c *Client) AddWiFiP2P(ctx context.Context, cfg WiFiP2PConfig) (*Connection, error) {
	return connection.Add(ctx, c.conn, cfg.Settings())
}

// AddOVSBridge creates and stores an Open vSwitch bridge profile.
func (c *Client) AddOVSBridge(ctx context.Context, cfg OVSBridgeConfig) (*Connection, error) {
	return connection.Add(ctx, c.conn, cfg.Settings())
}

// AddOVSPort creates and stores an Open vSwitch port profile.
func (c *Client) AddOVSPort(ctx context.Context, cfg OVSPortConfig) (*Connection, error) {
	return connection.Add(ctx, c.conn, cfg.Settings())
}

// AddOVSInterface creates and stores an Open vSwitch interface profile.
func (c *Client) AddOVSInterface(ctx context.Context, cfg OVSInterfaceConfig) (*Connection, error) {
	return connection.Add(ctx, c.conn, cfg.Settings())
}

// AddHotspot creates and stores an access-point-mode Wi-Fi profile.
func (c *Client) AddHotspot(ctx context.Context, cfg HotspotConfig) (*Connection, error) {
	return connection.Add(ctx, c.conn, cfg.Settings())
}

// AddVPN creates and stores a VPN profile.
func (c *Client) AddVPN(ctx context.Context, cfg VPNConfig) (*Connection, error) {
	return connection.Add(ctx, c.conn, cfg.Settings())
}

// ReadEthernetConfig reads and converts the profile's settings.
func (c *Client) ReadEthernetConfig(ctx context.Context, profile *Connection) (EthernetConfig, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return EthernetConfig{}, err
	}
	return ReadEthernetConfig(settings), nil
}

// ReadWiFiConfig reads and converts the profile's settings.
func (c *Client) ReadWiFiConfig(ctx context.Context, profile *Connection) (WiFiConfig, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return WiFiConfig{}, err
	}
	return ReadWiFiConfig(settings), nil
}

// ReadBridgeConfig reads and converts the profile's settings.
func (c *Client) ReadBridgeConfig(ctx context.Context, profile *Connection) (BridgeConfig, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return BridgeConfig{}, err
	}
	return ReadBridgeConfig(settings), nil
}

// ReadHotspotConfig reads and converts the profile's settings.
func (c *Client) ReadHotspotConfig(ctx context.Context, profile *Connection) (HotspotConfig, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return HotspotConfig{}, err
	}
	return ReadHotspotConfig(settings), nil
}

// ReadVPNConfig reads and converts the profile's settings.
func (c *Client) ReadVPNConfig(ctx context.Context, profile *Connection) (VPNConfig, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return VPNConfig{}, err
	}
	return ReadVPNConfig(settings), nil
}

// ReadVLANConfig reads and converts the profile's settings.
func (c *Client) ReadVLANConfig(ctx context.Context, profile *Connection) (VLANConfig, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return VLANConfig{}, err
	}
	return ReadVLANConfig(settings), nil
}

// ReadBondConfig reads and converts the profile's settings.
func (c *Client) ReadBondConfig(ctx context.Context, profile *Connection) (BondConfig, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return BondConfig{}, err
	}
	return ReadBondConfig(settings), nil
}

// ReadBondPortConfig reads and converts the profile's settings.
func (c *Client) ReadBondPortConfig(ctx context.Context, profile *Connection) (BondPortConfig, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return BondPortConfig{}, err
	}
	return ReadBondPortConfig(settings), nil
}

// ReadVXLANConfig reads and converts the profile's settings.
func (c *Client) ReadVXLANConfig(ctx context.Context, profile *Connection) (VXLANConfig, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return VXLANConfig{}, err
	}
	return ReadVXLANConfig(settings), nil
}

// ReadIPTunnelConfig reads and converts the profile's settings.
func (c *Client) ReadIPTunnelConfig(ctx context.Context, profile *Connection) (IPTunnelConfig, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return IPTunnelConfig{}, err
	}
	return ReadIPTunnelConfig(settings), nil
}

// ReadWiFiP2PConfig reads and converts the profile's settings.
func (c *Client) ReadWiFiP2PConfig(ctx context.Context, profile *Connection) (WiFiP2PConfig, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return WiFiP2PConfig{}, err
	}
	return ReadWiFiP2PConfig(settings), nil
}

// ReadOVSBridgeConfig reads and converts the profile's settings.
func (c *Client) ReadOVSBridgeConfig(ctx context.Context, profile *Connection) (OVSBridgeConfig, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return OVSBridgeConfig{}, err
	}
	return ReadOVSBridgeConfig(settings), nil
}

// ReadOVSPortConfig reads and converts the profile's settings.
func (c *Client) ReadOVSPortConfig(ctx context.Context, profile *Connection) (OVSPortConfig, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return OVSPortConfig{}, err
	}
	return ReadOVSPortConfig(settings), nil
}

// ReadOVSInterfaceConfig reads and converts the profile's settings.
func (c *Client) ReadOVSInterfaceConfig(ctx context.Context, profile *Connection) (OVSInterfaceConfig, error) {
	settings, err := profile.Settings(ctx)
	if err != nil {
		return OVSInterfaceConfig{}, err
	}
	return ReadOVSInterfaceConfig(settings), nil
}
