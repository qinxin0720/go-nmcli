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
	"errors"
	"fmt"
)

// OVSPortSpec describes one Open vSwitch port and its interfaces. Multiple
// interfaces make the port an OVS bond. VLANMode and Tag are taken from Port.
type OVSPortSpec struct {
	Port       OVSPortConfig
	Interfaces []OVSInterfaceConfig
}

// OVSBridgeSpec describes the profiles NetworkManager needs for an Open
// vSwitch bridge. ControllerUUID fields are filled automatically.
//
// Port/Interface are the original single-port form. Ports extends the same
// operation to multiple ports and to OVS bonds; do not mix the two forms.
type OVSBridgeSpec struct {
	Bridge    OVSBridgeConfig
	Port      OVSPortConfig
	Interface OVSInterfaceConfig
	Ports     []OVSPortSpec
}

// OVSPort groups the runtime profiles created for one OVS port. A port with
// multiple Interfaces is an OVS bond.
type OVSPort struct {
	Port       *Connection
	Interfaces []*Connection
}

// OVSBridge groups the bridge, port and interface profiles that make up one
// Open vSwitch bridge. Port and Interface point at the first created port and
// interface for compatibility with the single-port form; Ports contains every
// created port.
type OVSBridge struct {
	client    *Client
	Bridge    *Connection
	Port      *Connection
	Interface *Connection
	Ports     []OVSPort
}

// CreateOVSBridge creates an OVS bridge and its port/interface profiles.
// Missing IDs and interface names are derived from the bridge name; port
// controllers are set to the bridge UUID and interface controllers to their
// port UUID. If any step fails, already-created profiles are removed.
//
// Ports may describe access/trunk VLANs through OVSPortConfig.VLANMode/Tag and
// bonds through multiple Interfaces plus OVSPortConfig.BondMode.
func (c *Client) CreateOVSBridge(ctx context.Context, spec OVSBridgeSpec) (*OVSBridge, error) {
	spec, err := normalizeOVSBridgeSpec(spec)
	if err != nil {
		return nil, err
	}

	created := make([]*Connection, 0, 2+len(spec.Ports))
	ok := false
	defer func() {
		if ok {
			return
		}
		for i := len(created) - 1; i >= 0; i-- {
			_ = created[i].Delete(context.Background())
		}
	}()

	bridge, err := c.AddOVSBridge(ctx, spec.Bridge)
	if err != nil {
		return nil, err
	}
	created = append(created, bridge)

	bridgeUUID, err := bridge.UUID(ctx)
	if err != nil {
		return nil, err
	}

	ports := make([]OVSPort, 0, len(spec.Ports))
	for _, portSpec := range spec.Ports {
		portSpec.Port.ControllerUUID = bridgeUUID
		port, err := c.AddOVSPort(ctx, portSpec.Port)
		if err != nil {
			return nil, err
		}
		created = append(created, port)

		portUUID, err := port.UUID(ctx)
		if err != nil {
			return nil, err
		}

		runtimePort := OVSPort{Port: port}
		for _, ifaceSpec := range portSpec.Interfaces {
			ifaceSpec.ControllerUUID = portUUID
			iface, err := c.AddOVSInterface(ctx, ifaceSpec)
			if err != nil {
				return nil, err
			}
			created = append(created, iface)
			runtimePort.Interfaces = append(runtimePort.Interfaces, iface)
		}
		ports = append(ports, runtimePort)
	}

	ok = true
	out := &OVSBridge{
		client: c,
		Bridge: bridge,
		Ports:  ports,
	}
	if len(ports) > 0 {
		out.Port = ports[0].Port
		if len(ports[0].Interfaces) > 0 {
			out.Interface = ports[0].Interfaces[0]
		}
	}
	return out, nil
}

// Activate activates the first interface profile, which brings up the OVS
// bridge and its port. Use Client.Activate with a specific port interface for
// multi-port bridges.
func (b *OVSBridge) Activate(ctx context.Context, opts ActivationOptions) (*ActiveConnection, error) {
	if b == nil {
		return nil, fmt.Errorf("%w: nil OVS bridge", ErrInvalidArgs)
	}
	if len(b.Ports) > 0 && len(b.Ports[0].Interfaces) > 0 {
		return b.client.Activate(ctx, b.Ports[0].Interfaces[0], opts)
	}
	if b.Interface != nil {
		return b.client.Activate(ctx, b.Interface, opts)
	}
	return nil, fmt.Errorf("%w: OVS bridge has no interface profile", ErrInvalidArgs)
}

// Delete removes every interface and port profile and then the bridge profile
// in dependency order.
func (b *OVSBridge) Delete(ctx context.Context) error {
	if b == nil {
		return nil
	}
	if len(b.Ports) == 0 {
		if err := deleteOVSProfiles(ctx, []*Connection{b.Interface, b.Port}); err != nil {
			return err
		}
		return deleteOVSProfiles(ctx, []*Connection{b.Bridge})
	}

	for i := len(b.Ports) - 1; i >= 0; i-- {
		interfaces := b.Ports[i].Interfaces
		for j := len(interfaces) - 1; j >= 0; j-- {
			if err := deleteOVSProfiles(ctx, []*Connection{interfaces[j]}); err != nil {
				return err
			}
		}
		if err := deleteOVSProfiles(ctx, []*Connection{b.Ports[i].Port}); err != nil {
			return err
		}
	}
	return deleteOVSProfiles(ctx, []*Connection{b.Bridge})
}

func deleteOVSProfiles(ctx context.Context, profiles []*Connection) error {
	for _, profile := range profiles {
		if profile == nil {
			continue
		}
		if err := profile.Delete(ctx); err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
	}
	return nil
}

func normalizeOVSBridgeSpec(spec OVSBridgeSpec) (OVSBridgeSpec, error) {
	if spec.Bridge.ID == "" {
		return spec, fmt.Errorf("%w: OVS bridge ID is required", ErrInvalidArgs)
	}
	if spec.Bridge.Interface == "" {
		spec.Bridge.Interface = spec.Bridge.ID
	}
	if len(spec.Ports) > 0 {
		if spec.Port != (OVSPortConfig{}) || spec.Interface != (OVSInterfaceConfig{}) {
			return spec, fmt.Errorf("%w: use either Port/Interface or Ports, not both", ErrInvalidArgs)
		}
	} else {
		spec.Ports = []OVSPortSpec{{
			Port:       spec.Port,
			Interfaces: []OVSInterfaceConfig{spec.Interface},
		}}
	}

	ids := map[string]string{}
	names := map[string]string{}
	if err := registerOVSName(ids, "bridge profile", spec.Bridge.ID); err != nil {
		return spec, err
	}
	if err := registerOVSName(names, "bridge interface", spec.Bridge.Interface); err != nil {
		return spec, err
	}

	for i := range spec.Ports {
		port := &spec.Ports[i]
		if port.Port.ID == "" {
			port.Port.ID = indexedName(spec.Bridge.ID+"-port", i+1)
		}
		if port.Port.Interface == "" {
			port.Port.Interface = indexedName(spec.Bridge.Interface+"-port", i+1)
		}
		if err := registerOVSName(ids, "port profile", port.Port.ID); err != nil {
			return spec, err
		}
		if err := registerOVSName(names, "port interface", port.Port.Interface); err != nil {
			return spec, err
		}
		if len(port.Interfaces) == 0 {
			return spec, fmt.Errorf("%w: OVS port %q has no interfaces", ErrInvalidArgs, port.Port.ID)
		}

		for j := range port.Interfaces {
			iface := &port.Interfaces[j]
			if iface.ID == "" {
				if i == 0 && j == 0 {
					iface.ID = spec.Bridge.ID + "-iface"
				} else {
					iface.ID = indexedName(port.Port.ID+"-iface", j+1)
				}
			}
			if iface.Interface == "" {
				if i == 0 && j == 0 {
					iface.Interface = spec.Bridge.Interface + "-iface"
				} else {
					iface.Interface = indexedName(port.Port.Interface+"-iface", j+1)
				}
			}
			if iface.Type == "" {
				iface.Type = "internal"
			}
			if err := registerOVSName(ids, "interface profile", iface.ID); err != nil {
				return spec, err
			}
			if err := registerOVSName(names, "interface", iface.Interface); err != nil {
				return spec, err
			}
		}
	}

	spec.Port = spec.Ports[0].Port
	spec.Interface = spec.Ports[0].Interfaces[0]
	return spec, nil
}

func indexedName(base string, index int) string {
	if index <= 1 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, index)
}

func registerOVSName(seen map[string]string, kind, value string) error {
	if previous, ok := seen[value]; ok {
		return fmt.Errorf("%w: duplicate OVS %s %q (already used by %s)", ErrInvalidArgs, kind, value, previous)
	}
	seen[value] = kind
	return nil
}
