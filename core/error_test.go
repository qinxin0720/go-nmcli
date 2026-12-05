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
	"testing"

	"github.com/godbus/dbus/v5"
)

func TestWrapDBusError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want error
	}{
		{
			name: "permission",
			err:  dbus.Error{Name: "org.freedesktop.NetworkManager.PermissionDenied", Body: []any{"not allowed"}},
			want: ErrPermissionDenied,
		},
		{
			name: "not found",
			err:  dbus.Error{Name: "org.freedesktop.NetworkManager.NotFoundError", Body: []any{"no such thing"}},
			want: ErrNotFound,
		},
		{
			name: "invalid args",
			err:  dbus.Error{Name: "org.freedesktop.NetworkManager.InvalidArgs", Body: []any{"bad"}},
			want: ErrInvalidArgs,
		},
		{
			name: "unknown",
			err:  dbus.Error{Name: "org.freedesktop.NetworkManager.Failed", Body: []any{"oops"}},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wrapDBusError("Test", "/org/freedesktop/NetworkManager", tt.err)
			var e *Error
			if !errors.As(got, &e) {
				t.Fatalf("expected *Error, got %T", got)
			}
			if e.Message == "" {
				t.Fatal("message was not preserved")
			}
			if tt.want == nil {
				if errors.Is(got, ErrPermissionDenied) {
					t.Fatalf("unknown error mapped unexpectedly: %v", got)
				}
				return
			}
			if !errors.Is(got, tt.want) {
				t.Fatalf("errors.Is(%v, %v) = false", got, tt.want)
			}
		})
	}
}

func TestWrapDBusErrorNil(t *testing.T) {
	if got := wrapDBusError("op", noObject, nil); got != nil {
		t.Fatalf("wrapDBusError(nil) = %v", got)
	}
}

func TestWrapDBusErrorPreservesContext(t *testing.T) {
	for _, want := range []error{context.Canceled, context.DeadlineExceeded} {
		got := wrapDBusError("Status", noObject, want)
		if !errors.Is(got, want) {
			t.Fatalf("errors.Is(%v, %v) = false", got, want)
		}
	}
}

func TestWrapDBusErrorMapsClosedConnection(t *testing.T) {
	got := wrapDBusError("Status", noObject, dbus.ErrClosed)
	if !errors.Is(got, ErrClosed) {
		t.Fatalf("errors.Is(%v, ErrClosed) = false", got)
	}
}

func TestWrapDBusErrorPreservesPlainErrors(t *testing.T) {
	cause := errors.New("transport failure")
	got := wrapDBusError("Status", noObject, cause)
	if !errors.Is(got, cause) {
		t.Fatalf("errors.Is(%v, %v) = false", got, cause)
	}
}

func TestWrapDBusErrorMapsServiceAbsenceToNotFound(t *testing.T) {
	for _, name := range []string{
		"org.freedesktop.DBus.Error.ServiceUnknown",
		"org.freedesktop.DBus.Error.NameHasNoOwner",
	} {
		got := wrapDBusError("Status", noObject, dbus.Error{Name: name, Body: []any{"not running"}})
		if !errors.Is(got, ErrNotFound) {
			t.Fatalf("%s: errors.Is(%v, ErrNotFound) = false", name, got)
		}
	}
}
