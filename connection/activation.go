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

package connection

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

// ActivateConnection activates a profile on a device. specificObject may be
// an access point path for Wi-Fi, a base active connection for VPNs, or
// noObject ("/") otherwise.
func ActivateConnection(ctx context.Context, c *core.Conn, connection, device, specificObject dbus.ObjectPath) (dbus.ObjectPath, error) {
	var active dbus.ObjectPath
	err := c.SysObj().CallWithContext(ctx, core.ManagerInterface+".ActivateConnection", 0,
		connection, device, specificObject).Store(&active)
	return active, wrapDBusError("ActivateConnection", connection, err)
}

// AddAndActivateConnection creates a profile from settings and immediately
// activates it on a device.
func AddAndActivateConnection(ctx context.Context, c *core.Conn, settings Settings, device, specificObject dbus.ObjectPath) (connection, active dbus.ObjectPath, err error) {
	call := c.SysObj().CallWithContext(ctx, core.ManagerInterface+".AddAndActivateConnection", 0,
		map[string]map[string]dbus.Variant(settings), device, specificObject)
	if err := call.Store(&connection, &active); err != nil {
		return "", "", wrapDBusError("AddAndActivateConnection", device, err)
	}
	return connection, active, nil
}

// DeactivateConnection tears down an active connection.
func DeactivateConnection(ctx context.Context, c *core.Conn, active dbus.ObjectPath) error {
	err := c.SysObj().CallWithContext(ctx, core.ManagerInterface+".DeactivateConnection", 0, active).Store()
	return wrapDBusError("DeactivateConnection", active, err)
}

// --- connection up / down ------------------------------------------------------

// ActivationOptions customises activation performed by ActivateBySelector.
type ActivationOptions struct {
	Interface      string
	Device         dbus.ObjectPath
	AP             dbus.ObjectPath
	SpecificObject dbus.ObjectPath
	SecretsFile    string
	Timeout        time.Duration
}

// ActivateBySelector activates a profile addressed like "nmcli connection up".
// A zero selector is allowed when ActivationOptions.Interface or Device is set;
// NetworkManager then picks the best connection for that device, matching
// "nmcli connection up ifname <ifname>".
func ActivateBySelector(ctx context.Context, c *core.Conn, selector ConnectionSelector, opts ActivationOptions) (*ActiveConnection, error) {
	device := opts.Device
	if device == "" && opts.Interface != "" {
		var err error
		device, err = getDeviceByIPIface(ctx, c, opts.Interface)
		if err != nil {
			return nil, err
		}
	}
	if device == "" {
		// Let NetworkManager choose an available device.
		device = noObject
	}
	specific := opts.SpecificObject
	if specific == "" {
		specific = opts.AP
	}
	if specific == "" {
		specific = noObject
	}

	if selector.Kind == 0 && selector.Value == "" {
		if opts.Device == "" && opts.Interface == "" {
			return nil, fmt.Errorf("%w: connection up needs an ID or an interface", ErrInvalidArgs)
		}
		if opts.SecretsFile != "" {
			return nil, fmt.Errorf("%w: passwd-file requires a connection ID", ErrInvalidArgs)
		}
		path, err := ActivateConnection(ctx, c, noObject, device, specific)
		if err != nil {
			return nil, err
		}
		active := NewActiveConnection(c, path)
		timeout := opts.Timeout
		if timeout <= 0 {
			timeout = deadlineTimeout(ctx, 90*time.Second)
		}
		if err := active.WaitForState(ctx, timeout, ActiveStateActivated); err != nil {
			return nil, err
		}
		return active, nil
	}

	profile, err := ResolveConnection(ctx, c, selector)
	if err != nil {
		return nil, err
	}
	if opts.SecretsFile != "" {
		changes, err := ReadSecretFile(opts.SecretsFile)
		if err != nil {
			return nil, err
		}
		settings, err := profile.Settings(ctx)
		if err != nil {
			return nil, err
		}
		if err := ApplyChanges(settings, changes...); err != nil {
			return nil, err
		}
		if err := profile.UpdateUnsaved(ctx, settings); err != nil {
			return nil, err
		}
	}
	if _, err := ActivateConnection(ctx, c, profile.Path, device, specific); err != nil {
		return nil, err
	}
	return WaitForActivation(ctx, c, profile.Path, opts.Timeout)
}

// ReadSecretFile parses an nmcli-style password file.  Each non-empty line is
// "setting.property:value" or "setting.property=value".  Lines starting with
// '#' are ignored.
func ReadSecretFile(path string) ([]SettingChange, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var changes []SettingChange
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		separator := strings.IndexAny(line, ":=")
		if separator < 0 {
			return nil, fmt.Errorf("nmcli: invalid secret line %q", line)
		}
		key := strings.TrimSpace(line[:separator])
		section, property, ok := strings.Cut(key, ".")
		if !ok || section == "" || property == "" {
			return nil, fmt.Errorf("nmcli: invalid secret key %q", key)
		}
		changes = append(changes, SettingChange{
			Section:  section,
			Property: property,
			Value:    strings.TrimSpace(line[separator+1:]),
		})
	}
	if len(changes) == 0 {
		return nil, fmt.Errorf("nmcli: secret file %s contains no secrets", path)
	}
	return changes, nil
}

// DeactivateBySelectors deactivates every active connection matching any of
// the selectors, corresponding to "nmcli connection down ID...".
func DeactivateBySelectors(ctx context.Context, c *core.Conn, timeout time.Duration, selectors ...ConnectionSelector) error {
	if len(selectors) == 0 {
		return fmt.Errorf("%w: no connection selectors", ErrInvalidArgs)
	}
	for _, selector := range selectors {
		if err := deactivateBySelector(ctx, c, selector, timeout); err != nil {
			return err
		}
	}
	return nil
}

func deactivateBySelector(ctx context.Context, c *core.Conn, selector ConnectionSelector, timeout time.Duration) error {
	actives, err := ActiveConnectionsBy(ctx, c, selector)
	if err != nil {
		return err
	}
	if len(actives) == 0 {
		return fmt.Errorf("%w: no active connection matching %s", ErrNotFound, selector)
	}
	for _, active := range actives {
		if err := active.Deactivate(ctx); err != nil && !errors.Is(err, core.ErrNotFound) {
			return err
		}
	}
	if timeout <= 0 {
		// Match nmcli's default --wait timeout for "connection down".
		timeout = 10 * time.Second
	}
	waitCtx, cancel := context.WithTimeout(ctx, deadlineTimeout(ctx, timeout))
	defer cancel()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		remaining, err := ActiveConnectionsBy(ctx, c, selector)
		if err != nil {
			return err
		}
		if len(remaining) == 0 {
			return nil
		}
		select {
		case <-ticker.C:
		case <-waitCtx.Done():
			return fmt.Errorf("nmcli: waiting for deactivation of %s: %w", selector, waitCtx.Err())
		}
	}
}
