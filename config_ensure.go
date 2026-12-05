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

	"github.com/qinxin0720/go-nmcli/connection"
)

// EnsureConfigOptions controls EnsureConfigWith.
type EnsureConfigOptions struct {
	// Temporary creates or updates the profile in memory only.
	Temporary bool
}

// EnsureResult reports what EnsureConfig changed.
type EnsureResult struct {
	Connection *Connection
	Created    bool
	Changed    bool
}

// EnsureConfig creates the typed profile when its connection ID does not exist
// and otherwise applies only the missing or changed properties. The profile is
// matched by connection.id; typed configs do not carry an explicit UUID.
func (c *Client) EnsureConfig(ctx context.Context, desired TypedConfig) (*EnsureResult, error) {
	return c.EnsureConfigWith(ctx, desired, EnsureConfigOptions{})
}

// EnsureConfigTemporary is EnsureConfig with in-memory create/update
// semantics.
func (c *Client) EnsureConfigTemporary(ctx context.Context, desired TypedConfig) (*EnsureResult, error) {
	return c.EnsureConfigWith(ctx, desired, EnsureConfigOptions{Temporary: true})
}

// EnsureConfigWith is EnsureConfig with temporary update support.
func (c *Client) EnsureConfigWith(ctx context.Context, desired TypedConfig, opts EnsureConfigOptions) (*EnsureResult, error) {
	if c == nil {
		return nil, fmt.Errorf("%w: nil Client", ErrInvalidArgs)
	}
	if nilTypedConfig(desired) {
		return nil, fmt.Errorf("%w: nil config", ErrInvalidArgs)
	}

	settings := desired.Settings()
	id, desiredType, err := configIdentity(settings)
	if err != nil {
		return nil, err
	}

	profile, err := c.ConnectionByID(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return c.createEnsuredConfig(ctx, settings, opts)
	}
	if err != nil {
		return nil, err
	}

	current, err := profile.Settings(ctx)
	if err != nil {
		return nil, err
	}
	if err := checkConfigType(id, settingString(current, "connection", "type"), desiredType); err != nil {
		return nil, err
	}
	changed, err := c.applyConfig(ctx, profile, current, desired, opts.Temporary)
	if err != nil {
		return nil, err
	}
	return &EnsureResult{Connection: profile, Changed: changed}, nil
}

func (c *Client) createEnsuredConfig(ctx context.Context, settings Settings, opts EnsureConfigOptions) (*EnsureResult, error) {
	var (
		profile *Connection
		err     error
	)
	if opts.Temporary {
		profile, err = connection.AddTemporary(ctx, c.conn, settings)
	} else {
		profile, err = c.AddConnection(ctx, settings)
	}
	if err != nil {
		return nil, err
	}
	return &EnsureResult{Connection: profile, Created: true, Changed: true}, nil
}

func configIdentity(settings Settings) (id, connectionType string, err error) {
	id = settingString(settings, "connection", "id")
	if id == "" {
		return "", "", fmt.Errorf("%w: typed config has no connection ID", ErrInvalidArgs)
	}
	return id, settingString(settings, "connection", "type"), nil
}

func checkConfigType(id, currentType, desiredType string) error {
	if currentType == "" || desiredType == "" || currentType == desiredType {
		return nil
	}
	return fmt.Errorf("%w: connection %q exists with type %s, not %s",
		ErrAlreadyExists, id, currentType, desiredType)
}
