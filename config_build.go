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
	"github.com/godbus/dbus/v5"
)

// Settings builds the raw NetworkManager settings for the profile.
func (c BridgeConfig) Settings() Settings {
	opts := make([]SettingOption, 0, 6)
	if c.STP != nil {
		opts = append(opts, sectionOption(settingBridge, PropBridgeSTP(*c.STP)))
	}
	if c.MACAddress != "" {
		opts = append(opts, sectionOption(settingBridge, PropBridgeMACAddress(c.MACAddress)))
	}
	if c.Autoconnect != nil {
		opts = append(opts, WithAutoconnect(*c.Autoconnect))
	}
	if c.IPv4 != nil {
		opts = append(opts, c.IPv4.options()...)
	}
	if c.IPv6 != nil {
		opts = append(opts, c.IPv6.options()...)
	}
	return NewBridgeConnection(c.ID, c.Interface, opts...)
}

// Settings builds the raw NetworkManager settings for the profile.
func (c VLANConfig) Settings() Settings {
	opts := make([]SettingOption, 0, 4)
	if c.Autoconnect != nil {
		opts = append(opts, WithAutoconnect(*c.Autoconnect))
	}
	if c.IPv4 != nil {
		opts = append(opts, c.IPv4.options()...)
	}
	if c.IPv6 != nil {
		opts = append(opts, c.IPv6.options()...)
	}
	return NewVLANConnection(c.ID, c.Interface, c.Parent, c.VLANID, opts...)
}

// Settings builds the raw NetworkManager settings for the profile.
func (c BondConfig) Settings() Settings {
	opts := make([]SettingOption, 0, 5)
	if len(c.Options) > 0 {
		opts = append(opts, sectionOption(settingBond, PropBondOptions(c.Options...)))
	}
	if c.Autoconnect != nil {
		opts = append(opts, WithAutoconnect(*c.Autoconnect))
	}
	if c.IPv4 != nil {
		opts = append(opts, c.IPv4.options()...)
	}
	if c.IPv6 != nil {
		opts = append(opts, c.IPv6.options()...)
	}
	return NewBondConnection(c.ID, c.Interface, opts...)
}

// Settings builds the raw NetworkManager settings for the profile.
func (c BondPortConfig) Settings() Settings {
	return NewBondPortConnection(c.ID, c.Interface, c.ControllerUUID)
}

// Settings builds the raw NetworkManager settings for the profile.
func (c IPTunnelConfig) Settings() Settings {
	opts := make([]SettingOption, 0, 10)
	if c.Local != "" {
		opts = append(opts, sectionOption(settingIPTunnel, PropIPTunnelLocal(c.Local)))
	}
	if c.Parent != "" {
		opts = append(opts, sectionOption(settingIPTunnel, PropIPTunnelParent(c.Parent)))
	}
	if c.TTL != 0 {
		opts = append(opts, sectionOption(settingIPTunnel, PropIPTunnelTTL(c.TTL)))
	}
	if c.MTU != 0 {
		opts = append(opts, sectionOption(settingIPTunnel, PropIPTunnelMTU(c.MTU)))
	}
	if c.InputKey != "" {
		opts = append(opts, sectionOption(settingIPTunnel, PropIPTunnelInputKey(c.InputKey)))
	}
	if c.OutputKey != "" {
		opts = append(opts, sectionOption(settingIPTunnel, PropIPTunnelOutputKey(c.OutputKey)))
	}
	if c.PathMTUDiscovery != nil {
		opts = append(opts, sectionOption(settingIPTunnel, PropIPTunnelPathMTUDiscovery(*c.PathMTUDiscovery)))
	}
	if c.Autoconnect != nil {
		opts = append(opts, WithAutoconnect(*c.Autoconnect))
	}
	if c.IPv4 != nil {
		opts = append(opts, c.IPv4.options()...)
	}
	if c.IPv6 != nil {
		opts = append(opts, c.IPv6.options()...)
	}
	return NewIPTunnelConnection(c.ID, c.Interface, c.Mode, c.Remote, opts...)
}

// Settings builds the raw NetworkManager settings for the profile.
func (c WiFiP2PConfig) Settings() Settings {
	opts := make([]SettingOption, 0, 6)
	if c.WPSMethod != 0 {
		opts = append(opts, sectionOption(settingWiFiP2P, PropWiFiP2PWPSMethod(c.WPSMethod)))
	}
	if len(c.WFDIEs) > 0 {
		opts = append(opts, sectionOption(settingWiFiP2P, PropWiFiP2PWFDIEs(c.WFDIEs)))
	}
	if c.Autoconnect != nil {
		opts = append(opts, WithAutoconnect(*c.Autoconnect))
	}
	if c.IPv4 != nil {
		opts = append(opts, c.IPv4.options()...)
	}
	if c.IPv6 != nil {
		opts = append(opts, c.IPv6.options()...)
	}
	return NewWiFiP2PConnection(c.ID, c.Interface, c.Peer, opts...)
}

// Settings builds the raw NetworkManager settings for the profile.
func (c OVSBridgeConfig) Settings() Settings {
	opts := make([]SettingOption, 0, 5)
	if c.STP != nil {
		opts = append(opts, sectionOption(settingOVSBridge, PropOVSBridgeSTP(*c.STP)))
	}
	if c.RSTP != nil {
		opts = append(opts, sectionOption(settingOVSBridge, PropOVSBridgeRSTP(*c.RSTP)))
	}
	if c.McastSnooping != nil {
		opts = append(opts, sectionOption(settingOVSBridge, PropOVSBridgeMcastSnooping(*c.McastSnooping)))
	}
	if c.FailMode != "" {
		opts = append(opts, sectionOption(settingOVSBridge, PropOVSBridgeFailMode(c.FailMode)))
	}
	if c.DatapathType != "" {
		opts = append(opts, sectionOption(settingOVSBridge, PropOVSBridgeDatapathType(c.DatapathType)))
	}
	return NewOVSBridgeConnection(c.ID, c.Interface, opts...)
}

// Settings builds the raw NetworkManager settings for the profile.
func (c OVSPortConfig) Settings() Settings {
	opts := make([]SettingOption, 0, 6)
	if c.VLANMode != "" {
		opts = append(opts, sectionOption(settingOVSPort, PropOVSPortVLANMode(c.VLANMode)))
	}
	if c.Tag != 0 {
		opts = append(opts, sectionOption(settingOVSPort, PropOVSPortTag(c.Tag)))
	}
	if c.LACP != "" {
		opts = append(opts, sectionOption(settingOVSPort, PropOVSPortLACP(c.LACP)))
	}
	if c.BondMode != "" {
		opts = append(opts, sectionOption(settingOVSPort, PropOVSPortBondMode(c.BondMode)))
	}
	if c.BondUpdelay != 0 {
		opts = append(opts, sectionOption(settingOVSPort, PropOVSPortBondUpdelay(c.BondUpdelay)))
	}
	if c.BondDowndelay != 0 {
		opts = append(opts, sectionOption(settingOVSPort, PropOVSPortBondDowndelay(c.BondDowndelay)))
	}
	return NewOVSPortConnection(c.ID, c.Interface, c.ControllerUUID, opts...)
}

// Settings builds the raw NetworkManager settings for the profile.
func (c OVSInterfaceConfig) Settings() Settings {
	opts := make([]SettingOption, 0, 6)
	if c.OFPortRequest != 0 {
		opts = append(opts, sectionOption(settingOVSInterface, PropOVSInterfaceOFPortRequest(c.OFPortRequest)))
	}
	if c.Autoconnect != nil {
		opts = append(opts, WithAutoconnect(*c.Autoconnect))
	}
	if c.IPv4 != nil {
		opts = append(opts, c.IPv4.options()...)
	}
	if c.IPv6 != nil {
		opts = append(opts, c.IPv6.options()...)
	}
	return NewOVSInterfaceConnection(c.ID, c.Interface, c.ControllerUUID, c.Type, opts...)
}

// Settings builds the raw NetworkManager settings for the profile.
func (c VXLANConfig) Settings() Settings {
	opts := make([]SettingOption, 0, 8)
	if c.Local != "" {
		opts = append(opts, sectionOption(settingVXLAN, PropVXLANLocal(c.Local)))
	}
	if c.DestinationPort != 0 {
		opts = append(opts, sectionOption(settingVXLAN, PropVXLANDestinationPort(c.DestinationPort)))
	}
	if c.Learning != nil {
		opts = append(opts, sectionOption(settingVXLAN, PropVXLANLearning(*c.Learning)))
	}
	if c.Ageing != 0 {
		opts = append(opts, sectionOption(settingVXLAN, PropVXLANAgeing(c.Ageing)))
	}
	if c.Autoconnect != nil {
		opts = append(opts, WithAutoconnect(*c.Autoconnect))
	}
	if c.IPv4 != nil {
		opts = append(opts, c.IPv4.options()...)
	}
	if c.IPv6 != nil {
		opts = append(opts, c.IPv6.options()...)
	}
	return NewVXLANConnection(c.ID, c.Interface, c.Parent, c.Remote, c.VNI, opts...)
}

// Settings builds the raw NetworkManager settings for the profile.
func (c HotspotConfig) Settings() Settings {
	opts := make([]SettingOption, 0, 2)
	if c.Band != "" {
		opts = append(opts, WithWirelessBand(c.Band))
	}
	if c.Channel != 0 {
		opts = append(opts, WithWirelessChannel(c.Channel))
	}
	return NewHotspot(c.ID, c.SSID, c.Password, c.Interface, opts...)
}

// Settings builds the raw NetworkManager settings for the profile.
func (c VPNConfig) Settings() Settings {
	opts := make([]SettingOption, 0, 4)
	if c.Autoconnect != nil {
		opts = append(opts, WithAutoconnect(*c.Autoconnect))
	}
	if c.IPv4 != nil {
		opts = append(opts, c.IPv4.options()...)
	}
	if c.IPv6 != nil {
		opts = append(opts, c.IPv6.options()...)
	}
	settings := NewVPNConnection(c.ID, c.ServiceType, opts...)
	if settings["vpn"] == nil {
		settings["vpn"] = NewSetting("vpn").Props
	}
	for key, value := range c.Data {
		settings["vpn"][key] = dbus.MakeVariant(value)
	}
	return settings
}

func (c IPv4Config) options() []SettingOption {
	method := c.Method
	if method == "" {
		if len(c.Addresses) > 0 {
			method = "manual"
		} else {
			method = "auto"
		}
	}
	opts := []SettingOption{sectionOption(settingIPv4, PropIPv4Method(method))}
	if len(c.Addresses) > 0 {
		opts = append(opts, sectionOption(settingIPv4, PropIPv4AddressData(c.Addresses...)))
	}
	if gateway := firstGateway(c.Gateway, c.Addresses); gateway != "" {
		opts = append(opts, sectionOption(settingIPv4, PropIPv4Gateway(gateway)))
	}
	if len(c.DNS) > 0 {
		opts = append(opts, sectionOption(settingIPv4, PropIPv4DNS(c.DNS...)))
	}
	if len(c.SearchDomains) > 0 {
		opts = append(opts, sectionOption(settingIPv4, PropIPSearchDomains(c.SearchDomains...)))
	}
	if len(c.Routes) > 0 {
		opts = append(opts, sectionOption(settingIPv4, PropIPv4RouteData(c.Routes...)))
	}
	return opts
}

func (c IPv6Config) options() []SettingOption {
	method := c.Method
	if method == "" {
		if len(c.Addresses) > 0 {
			method = "manual"
		} else {
			method = "auto"
		}
	}
	opts := []SettingOption{sectionOption(settingIPv6, PropIPv6Method(method))}
	if len(c.Addresses) > 0 {
		opts = append(opts, sectionOption(settingIPv6, PropIPv6AddressData(c.Addresses...)))
	}
	if gateway := firstGateway(c.Gateway, c.Addresses); gateway != "" {
		opts = append(opts, sectionOption(settingIPv6, PropIPv6Gateway(gateway)))
	}
	if len(c.DNS) > 0 {
		opts = append(opts, sectionOption(settingIPv6, PropIPv6DNS(c.DNS...)))
	}
	if len(c.SearchDomains) > 0 {
		opts = append(opts, sectionOption(settingIPv6, PropIPSearchDomains(c.SearchDomains...)))
	}
	if len(c.Routes) > 0 {
		opts = append(opts, sectionOption(settingIPv6, PropIPv6RouteData(c.Routes...)))
	}
	return opts
}

func firstGateway(explicit string, addresses []IPv4Address) string {
	if explicit != "" {
		return explicit
	}
	for _, addr := range addresses {
		if addr.Gateway != "" {
			return addr.Gateway
		}
	}
	return ""
}

func sectionOption(section string, props ...Property) SettingOption {
	return func(settings Settings) {
		if settings[section] == nil {
			settings[section] = NewSetting(section).Props
		}
		for _, prop := range props {
			settings[section][prop.Name] = prop.Value
		}
	}
}
