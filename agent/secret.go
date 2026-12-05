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
	"fmt"
	"sync"

	"github.com/godbus/dbus/v5"
	"github.com/qinxin0720/go-nmcli/core"
)

// NetworkManager expects the secret agent object at this fixed path.
const (
	secretAgentPath      = dbus.ObjectPath("/org/freedesktop/NetworkManager/SecretAgent")
	secretAgentInterface = "org.freedesktop.NetworkManager.SecretAgent"

	noSecretsError = "org.freedesktop.NetworkManager.SecretAgent.NoSecrets"
	agentError     = "org.freedesktop.NetworkManager.SecretAgent.Error"
)

// Settings is the shared settings map type.
type Settings = core.Settings

// SecretRequest describes one GetSecrets call from NetworkManager.
type SecretRequest struct {
	// Connection is the full settings of the connection being activated.
	Connection Settings
	// ConnectionPath is the stored profile path, or "/" for a new connection.
	ConnectionPath dbus.ObjectPath
	// SettingName is the setting that needs secrets, for example
	// "802-11-wireless-security", "802-1x" or "vpn".
	SettingName string
	// Hints may contain "agent-owned", "not-saved", "user:<name>" and similar.
	Hints []string
	// Flags mirrors NMSettingsGetSecretsFlags.
	Flags uint32
}

// SecretProvider returns secrets for req, keyed by setting name. Returning
// core.ErrNoSecrets tells NetworkManager that this agent cannot supply them.
// The provider may watch ctx for cancellation (the CancelGetSecrets call).
type SecretProvider func(ctx context.Context, req SecretRequest) (Settings, error)

// SecretAgent answers NetworkManager secret requests with provider. Register
// it before activating connections that need secrets and Unregister it at
// shutdown.
//
// SaveSecrets and DeleteSecrets are accepted and ignored: the agent is
// read-only. Providers that own persistent secrets can persist them
// themselves before returning.
type SecretAgent struct {
	c        *core.Conn
	provider SecretProvider

	mu       sync.Mutex
	inflight map[string]context.CancelFunc
}

// NewSecretAgent returns an agent backed by provider. Validation happens in
// Register and GetSecrets, so a nil connection or provider is accepted here.
func NewSecretAgent(c *core.Conn, provider SecretProvider) *SecretAgent {
	return &SecretAgent{c: c, provider: provider, inflight: map[string]context.CancelFunc{}}
}

// Register exports the agent object and registers it with NetworkManager under
// identifier (for example "my-app"). NetworkManager routes later secret
// requests to provider.
func (a *SecretAgent) Register(ctx context.Context, identifier string) error {
	if a == nil || a.c == nil {
		return fmt.Errorf("%w: nil secret agent", core.ErrInvalidArgs)
	}
	if identifier == "" {
		return fmt.Errorf("%w: empty agent identifier", core.ErrInvalidArgs)
	}
	if err := a.c.Export(a, secretAgentPath, secretAgentInterface); err != nil {
		return err
	}
	err := a.c.ObjectAt(core.AgentManagerPath).CallWithContext(ctx,
		core.AgentManagerInterface+".Register", 0, identifier).Store()
	if err != nil {
		_ = a.c.Export(nil, secretAgentPath, secretAgentInterface)
		return core.WrapDBusError("AgentManager.Register", core.AgentManagerPath, err)
	}
	return nil
}

// Unregister removes the registration and the exported object, and cancels
// in-flight requests. It is a no-op when the agent was never registered on a
// live bus.
func (a *SecretAgent) Unregister(ctx context.Context) error {
	if a == nil || a.c == nil {
		return nil
	}
	a.cancelAll()
	if err := a.c.Export(nil, secretAgentPath, secretAgentInterface); errors.Is(err, core.ErrClosed) {
		return nil
	}
	err := a.c.ObjectAt(core.AgentManagerPath).CallWithContext(ctx,
		core.AgentManagerInterface+".Unregister", 0).Store()
	return core.WrapDBusError("AgentManager.Unregister", core.AgentManagerPath, err)
}

// GetSecrets implements org.freedesktop.NetworkManager.SecretAgent.GetSecrets.
// NetworkManager calls it when a connection needs credentials.
func (a *SecretAgent) GetSecrets(connection map[string]map[string]dbus.Variant, connectionPath dbus.ObjectPath, settingName string, hints []string, flags uint32) (map[string]map[string]dbus.Variant, *dbus.Error) {
	if a == nil || a.provider == nil {
		return nil, dbus.NewError(agentError, []any{"secret agent has no provider"})
	}

	ctx, done := a.requestContext(connectionPath, settingName)
	defer done()

	secrets, err := a.provider(ctx, SecretRequest{
		Connection:     connection,
		ConnectionPath: connectionPath,
		SettingName:    settingName,
		Hints:          hints,
		Flags:          flags,
	})
	if err != nil {
		if errors.Is(err, core.ErrNoSecrets) {
			return nil, dbus.NewError(noSecretsError, []any{err.Error()})
		}
		return nil, dbus.NewError(agentError, []any{err.Error()})
	}
	if secrets == nil {
		return nil, nil
	}
	return secrets, nil
}

// CancelGetSecrets implements
// org.freedesktop.NetworkManager.SecretAgent.CancelGetSecrets and cancels the
// provider call for the connection and setting.
func (a *SecretAgent) CancelGetSecrets(connectionPath dbus.ObjectPath, settingName string) *dbus.Error {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	if cancel, ok := a.inflight[requestKey(connectionPath, settingName)]; ok {
		cancel()
	}
	a.mu.Unlock()
	return nil
}

// SaveSecrets implements
// org.freedesktop.NetworkManager.SecretAgent.SaveSecrets. The agent is
// read-only, so the request is acknowledged without persisting anything.
func (a *SecretAgent) SaveSecrets(connection map[string]map[string]dbus.Variant, connectionPath dbus.ObjectPath) *dbus.Error {
	return nil
}

// DeleteSecrets implements
// org.freedesktop.NetworkManager.SecretAgent.DeleteSecrets. The agent is
// read-only, so the request is a no-op.
func (a *SecretAgent) DeleteSecrets(connection map[string]map[string]dbus.Variant, connectionPath dbus.ObjectPath) *dbus.Error {
	return nil
}

// requestContext returns a cancellable context for one provider call and a
// cleanup function that removes it from the in-flight set.
func (a *SecretAgent) requestContext(connectionPath dbus.ObjectPath, settingName string) (context.Context, func()) {
	ctx, cancel := context.WithCancel(context.Background())
	key := requestKey(connectionPath, settingName)

	a.mu.Lock()
	if previous, ok := a.inflight[key]; ok {
		previous()
	}
	a.inflight[key] = cancel
	a.mu.Unlock()

	return ctx, func() {
		a.mu.Lock()
		delete(a.inflight, key)
		a.mu.Unlock()
		cancel()
	}
}

func (a *SecretAgent) cancelAll() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, cancel := range a.inflight {
		cancel()
	}
	a.inflight = map[string]context.CancelFunc{}
}

func requestKey(connectionPath dbus.ObjectPath, settingName string) string {
	return string(connectionPath) + "/" + settingName
}
