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

	"github.com/qinxin0720/go-nmcli/core"
)

func TestClientWithConn(t *testing.T) {
	conn := core.NewWithObjects(nil, nil)
	client := NewClientWithConn(conn)
	if client.Conn() != conn {
		t.Fatal("Client.Conn() did not return the adopted connection")
	}

	// Close is safe to call once and again.
	client.Close()
	client.Close()
}

func TestNilClientClose(t *testing.T) {
	var client *Client
	client.Close() // must not panic
}

func TestClientCreateBridgeRequiresID(t *testing.T) {
	client := NewClientWithConn(core.NewWithObjects(nil, nil))
	defer client.Close()

	_, err := client.CreateBridge(context.Background(), BridgeConfig{Interface: "br0"})
	if !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("CreateBridge without ID: err = %v, want ErrInvalidArgs", err)
	}
}

func TestClientConnectProfileValidation(t *testing.T) {
	client := NewClientWithConn(core.NewWithObjects(nil, nil))
	defer client.Close()

	if _, err := client.ConnectProfile(context.Background(), "", "eth0"); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("ConnectProfile without ID: err = %v, want ErrInvalidArgs", err)
	}
}

func TestClientCreateSoftwareValidation(t *testing.T) {
	client := NewClientWithConn(core.NewWithObjects(nil, nil))
	defer client.Close()
	ctx := context.Background()

	if _, err := client.CreateBond(ctx, BondConfig{Interface: "bnd0"}); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("CreateBond without ID: err = %v, want ErrInvalidArgs", err)
	}
	if _, err := client.CreateVLAN(ctx, VLANConfig{ID: "vl0"}); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("CreateVLAN without parent: err = %v, want ErrInvalidArgs", err)
	}
	if _, err := client.CreateVXLAN(ctx, VXLANConfig{ID: "vx0", Parent: "eth0", Remote: "239.1.1.1"}); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("CreateVXLAN with zero VNI: err = %v, want ErrInvalidArgs", err)
	}
}

func TestClientLifecycle(t *testing.T) {
	var nilClient *Client
	if nilClient.Connected() {
		t.Fatal("nil Client reports Connected")
	}
	if nilClient.Done() != nil {
		t.Fatal("nil Client has a non-nil Done channel")
	}

	conn := core.NewWithObjects(nil, nil)
	client := NewClientWithConn(conn)
	if client.Connected() {
		t.Fatal("Client without D-Bus sockets reports Connected")
	}
	select {
	case <-client.Done():
		t.Fatal("Done closed before Close")
	default:
	}

	client.Close()
	select {
	case <-client.Done():
	default:
		t.Fatal("Done not closed after Close")
	}
}

func TestWatchNilObjects(t *testing.T) {
	client := NewClientWithConn(nil)
	if _, _, err := client.WatchDevice(context.Background(), nil); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("WatchDevice(nil) error = %v, want ErrInvalidArgs", err)
	}
	if _, _, err := client.WatchConnection(context.Background(), nil); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("WatchConnection(nil) error = %v, want ErrInvalidArgs", err)
	}
	if _, err := client.ConnectWiFiAP(context.Background(), "wlan0", nil, ""); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("ConnectWiFiAP(nil) error = %v, want ErrInvalidArgs", err)
	}
	if _, err := client.Activate(context.Background(), nil, ActivationOptions{}); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("Activate(nil) error = %v, want ErrInvalidArgs", err)
	}
	if err := client.Deactivate(context.Background(), nil, 0); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("Deactivate(nil) error = %v, want ErrInvalidArgs", err)
	}
}

func TestClientLoadKeyfilesValidation(t *testing.T) {
	client := NewClientWithConn(core.NewWithObjects(nil, nil))
	defer client.Close()

	if _, err := client.LoadKeyfiles(context.Background()); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("no paths: err = %v, want ErrInvalidArgs", err)
	}
}

func TestClientModifyEditValidation(t *testing.T) {
	client := NewClientWithConn(core.NewWithObjects(nil, nil))
	defer client.Close()
	ctx := context.Background()

	if err := client.Modify(ctx, nil); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("Modify(nil): err = %v, want ErrInvalidArgs", err)
	}
	if err := client.Edit(ctx, nil, Update2ToDisk, 0); !errors.Is(err, ErrInvalidArgs) {
		t.Fatalf("Edit(nil): err = %v, want ErrInvalidArgs", err)
	}
}
