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

package agent

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

func TestGetSecretsCallsProvider(t *testing.T) {
	var got SecretRequest
	provider := func(ctx context.Context, req SecretRequest) (Settings, error) {
		got = req
		return Settings{
			"802-11-wireless-security": {"psk": dbus.MakeVariant("s3cret")},
		}, nil
	}
	a := NewSecretAgent(core.NewWithObjects(nil, nil), provider)

	connection := map[string]map[string]dbus.Variant{
		"connection": {"id": dbus.MakeVariant("Home")},
	}
	secrets, dbusErr := a.GetSecrets(connection, dbus.ObjectPath("/profile"),
		"802-11-wireless-security", []string{"agent-owned"}, 1)
	if dbusErr != nil {
		t.Fatalf("GetSecrets error: %v", dbusErr)
	}
	if got.SettingName != "802-11-wireless-security" || got.ConnectionPath != "/profile" ||
		got.Flags != 1 || len(got.Hints) != 1 || got.Hints[0] != "agent-owned" {
		t.Fatalf("provider request = %+v", got)
	}
	if id, _ := got.Connection["connection"]["id"].Value().(string); id != "Home" {
		t.Fatalf("provider connection id = %q, want Home", id)
	}
	if psk, _ := secrets["802-11-wireless-security"]["psk"].Value().(string); psk != "s3cret" {
		t.Fatalf("returned psk = %q, want s3cret", psk)
	}
}

func TestGetSecretsErrors(t *testing.T) {
	c := core.NewWithObjects(nil, nil)

	noSecrets := NewSecretAgent(c, func(context.Context, SecretRequest) (Settings, error) {
		return nil, core.ErrNoSecrets
	})
	if _, dbusErr := noSecrets.GetSecrets(map[string]map[string]dbus.Variant{}, "/", "vpn", nil, 0); dbusErr == nil || dbusErr.Name != noSecretsError {
		t.Fatalf("ErrNoSecrets mapped to %v, want %s", dbusErr, noSecretsError)
	}

	failing := NewSecretAgent(c, func(context.Context, SecretRequest) (Settings, error) {
		return nil, errors.New("boom")
	})
	if _, dbusErr := failing.GetSecrets(map[string]map[string]dbus.Variant{}, "/", "vpn", nil, 0); dbusErr == nil || dbusErr.Name != agentError {
		t.Fatalf("provider error mapped to %v, want %s", dbusErr, agentError)
	}

	noProvider := NewSecretAgent(c, nil)
	if _, dbusErr := noProvider.GetSecrets(map[string]map[string]dbus.Variant{}, "/", "vpn", nil, 0); dbusErr == nil {
		t.Fatal("agent without a provider returned no error")
	}
}

func TestCancelGetSecrets(t *testing.T) {
	started := make(chan struct{})
	provider := func(ctx context.Context, req SecretRequest) (Settings, error) {
		close(started)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	a := NewSecretAgent(core.NewWithObjects(nil, nil), provider)

	done := make(chan *dbus.Error, 1)
	go func() {
		_, err := a.GetSecrets(map[string]map[string]dbus.Variant{}, dbus.ObjectPath("/p"), "vpn", nil, 0)
		done <- err
	}()

	<-started
	if dbusErr := a.CancelGetSecrets("/p", "vpn"); dbusErr != nil {
		t.Fatalf("CancelGetSecrets error: %v", dbusErr)
	}
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("cancelled request returned no error")
		}
	case <-time.After(time.Second):
		t.Fatal("cancelled request did not return")
	}
}

func TestRegisterValidation(t *testing.T) {
	var nilAgent *SecretAgent
	if err := nilAgent.Register(context.Background(), "x"); !errors.Is(err, core.ErrInvalidArgs) {
		t.Fatalf("nil agent: err = %v, want ErrInvalidArgs", err)
	}

	a := NewSecretAgent(core.NewWithObjects(nil, nil), nil)
	if err := a.Register(context.Background(), ""); !errors.Is(err, core.ErrInvalidArgs) {
		t.Fatalf("empty identifier: err = %v, want ErrInvalidArgs", err)
	}
	// A test Conn has no bus, so exporting the agent object fails.
	if err := a.Register(context.Background(), "x"); !errors.Is(err, core.ErrClosed) {
		t.Fatalf("register without bus: err = %v, want ErrClosed", err)
	}
	if err := a.Unregister(context.Background()); err != nil {
		t.Fatalf("Unregister on a test Conn: err = %v, want nil", err)
	}
}
