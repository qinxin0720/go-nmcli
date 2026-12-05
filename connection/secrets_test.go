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
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

type secretsRecorder struct {
	dbus.BusObject
	secrets Settings
}

func (r *secretsRecorder) CallWithContext(_ context.Context, method string, _ dbus.Flags, _ ...any) *dbus.Call {
	if method == dbusSettingsConnectionInterface+".GetSecrets" {
		return &dbus.Call{Body: []any{map[string]map[string]dbus.Variant(r.secrets)}}
	}
	return &dbus.Call{}
}

func TestConnectionWiFiPassword(t *testing.T) {
	recorder := &secretsRecorder{secrets: Settings{
		settingWirelessSecurity: {
			"psk": dbus.MakeVariant("secret"),
		},
	}}
	c := core.NewWithObjects(nil, recorder)
	profile := NewConnection(c, dbus.ObjectPath(core.SettingsPath))

	psk, err := profile.WiFiPassword(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if psk != "secret" {
		t.Fatalf("psk = %q", psk)
	}

	recorder.secrets = Settings{}
	if _, err := profile.WiFiPassword(context.Background()); !errors.Is(err, ErrNoSecrets) {
		t.Fatalf("err = %v, want ErrNoSecrets", err)
	}
}

func TestConnectionWiFiPasswordWEP(t *testing.T) {
	recorder := &secretsRecorder{secrets: Settings{
		settingWirelessSecurity: {"wep-key0": dbus.MakeVariant("wepkey")},
	}}
	c := core.NewWithObjects(nil, recorder)
	profile := NewConnection(c, dbus.ObjectPath(core.SettingsPath))

	key, err := profile.WiFiPassword(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if key != "wepkey" {
		t.Fatalf("WEP key = %q, want wepkey", key)
	}
}

func TestConnectionWiFiPasswordEnterprise(t *testing.T) {
	recorder := &secretsRecorder{secrets: Settings{
		setting8021X: {"password": dbus.MakeVariant("enterprise")},
	}}
	c := core.NewWithObjects(nil, recorder)
	profile := NewConnection(c, dbus.ObjectPath(core.SettingsPath))

	password, err := profile.WiFiPassword(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if password != "enterprise" {
		t.Fatalf("802.1X password = %q, want enterprise", password)
	}
}
