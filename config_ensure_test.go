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
	"testing"
)

func TestConfigIdentity(t *testing.T) {
	settings := EthernetConfig{
		ID:        "office",
		Interface: "eth0",
	}.Settings()
	id, typ, err := configIdentity(settings)
	if err != nil {
		t.Fatal(err)
	}
	if id != "office" || typ != "802-3-ethernet" {
		t.Fatalf("identity = %q, %q", id, typ)
	}
}

func TestConfigIdentityRequiresID(t *testing.T) {
	_, _, err := configIdentity(EthernetConfig{Interface: "eth0"}.Settings())
	if !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("err = %v, want ErrInvalidArgs", err)
	}
}

func TestCheckConfigType(t *testing.T) {
	if err := checkConfigType("eth0", "802-3-ethernet", "802-3-ethernet"); err != nil {
		t.Fatal(err)
	}
	if err := checkConfigType("eth0", "", "802-3-ethernet"); err != nil {
		t.Fatal(err)
	}
	err := checkConfigType("eth0", "802-11-wireless", "802-3-ethernet")
	if !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("err = %v, want ErrAlreadyExists", err)
	}
}

func TestEnsureConfigRejectsNil(t *testing.T) {
	var nilClient *Client
	if _, err := nilClient.EnsureConfig(context.Background(), nil); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("nil client error = %v, want ErrInvalidArgs", err)
	}
	client := &Client{}
	if _, err := client.EnsureConfig(context.Background(), nil); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("nil config error = %v, want ErrInvalidArgs", err)
	}
}
