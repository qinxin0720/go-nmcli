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

package core

import (
	"context"
	"errors"
	"fmt"

	"github.com/godbus/dbus/v5"
)

// Sentinel errors.  Use errors.Is to classify failures returned by this
// package.
var (
	ErrPermissionDenied = errors.New("nmcli: permission denied")
	ErrNotFound         = errors.New("nmcli: not found")
	ErrInvalidArgs      = errors.New("nmcli: invalid arguments")
	ErrAlreadyExists    = errors.New("nmcli: already exists")
	ErrNoSecrets        = errors.New("nmcli: no secrets available")
	ErrDeviceBusy       = errors.New("nmcli: device busy")
	ErrNotSupported     = errors.New("nmcli: not supported by this NetworkManager version")
	ErrChannelFull      = errors.New("nmcli: event channel full, event dropped")
	ErrClosed           = errors.New("nmcli: connection closed")
	ErrIPConflict       = errors.New("nmcli: IP configuration conflict")
)

// Error is a D-Bus error enriched with the operation and object path that
// caused it.
type Error struct {
	Op      string
	Name    string
	Message string
	Path    dbus.ObjectPath
	cause   error
}

func (e *Error) Error() string {
	if e.Path != "" && e.Path != noObject {
		return fmt.Sprintf("nmcli: %s on %s: %s: %s", e.Op, e.Path, e.Name, e.Message)
	}
	return fmt.Sprintf("nmcli: %s: %s: %s", e.Op, e.Name, e.Message)
}

// Unwrap returns the sentinel error corresponding to the D-Bus error name, if
// one exists.
func (e *Error) Unwrap() error { return e.cause }

func dbusErrorName(err error) (string, string) {
	var de dbus.Error
	if errors.As(err, &de) {
		msg := ""
		if len(de.Body) > 0 {
			msg, _ = de.Body[0].(string)
		}
		return de.Name, msg
	}

	var dep *dbus.Error
	if errors.As(err, &dep) && dep != nil {
		msg := ""
		if len(dep.Body) > 0 {
			msg, _ = dep.Body[0].(string)
		}
		return dep.Name, msg
	}

	return "", err.Error()
}

func sentinelForName(name string) error {
	switch name {
	case "org.freedesktop.NetworkManager.PermissionDenied",
		"org.freedesktop.DBus.Error.AccessDenied",
		"org.freedesktop.DBus.Error.AuthFailed":
		return ErrPermissionDenied
	case "org.freedesktop.NetworkManager.NotFoundError",
		"org.freedesktop.NetworkManager.UnknownDevice",
		"org.freedesktop.DBus.Error.UnknownObject",
		"org.freedesktop.DBus.Error.UnknownMethod",
		"org.freedesktop.DBus.Error.ServiceUnknown",
		"org.freedesktop.DBus.Error.NameHasNoOwner":
		return ErrNotFound
	case "org.freedesktop.NetworkManager.InvalidArgs",
		"org.freedesktop.DBus.Error.InvalidArgs":
		return ErrInvalidArgs
	case "org.freedesktop.NetworkManager.AlreadyExists",
		"org.freedesktop.NetworkManager.Connection.AlreadyExists":
		return ErrAlreadyExists
	case "org.freedesktop.NetworkManager.NoSecrets",
		"org.freedesktop.NetworkManager.Secrets.Unavailable":
		return ErrNoSecrets
	case "org.freedesktop.NetworkManager.Device.Busy":
		return ErrDeviceBusy
	case "org.freedesktop.NetworkManager.NotSupported",
		"org.freedesktop.DBus.Error.UnknownProperty":
		return ErrNotSupported
	default:
		return nil
	}
}

// WrapDBusError maps a D-Bus error to the package's exported Error type.
func WrapDBusError(op string, path dbus.ObjectPath, err error) error {
	return wrapDBusError(op, path, err)
}

func wrapDBusError(op string, path dbus.ObjectPath, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrClosed) || errors.Is(err, dbus.ErrClosed) {
		return fmt.Errorf("nmcli: %s: %w", op, ErrClosed)
	}
	// Context cancellation must stay usable with errors.Is(err,
	// context.Canceled) and errors.Is(err, context.DeadlineExceeded).
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("nmcli: %s: %w", op, err)
	}

	name, msg := dbusErrorName(err)
	if name == "" {
		// Not a D-Bus error (I/O failure, encoding problem, ...). Preserve
		// the original error instead of inventing a D-Bus error name so
		// errors.Is/As still work for the underlying cause.
		return fmt.Errorf("nmcli: %s: %w", op, err)
	}
	return &Error{
		Op:      op,
		Name:    name,
		Message: msg,
		Path:    path,
		cause:   sentinelForName(name),
	}
}
