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

package connection_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	nmcli "github.com/qinxin0720/go-nmcli"
	"github.com/qinxin0720/go-nmcli/connection"
	"github.com/qinxin0720/go-nmcli/internal/testutil"
)

const (
	testProfileID        = "nmcli-test-profile"
	testCloneProfileID   = "nmcli-test-profile-clone"
	testEditProfileID    = "nmcli-test-profile-edit"
	testMigrateProfileID = "nmcli-test-profile-migrate"

	// testIface is required by the activation test. Leave it empty to skip;
	// set it to an interface that is safe to disconnect.
	testIface = ""

	listenDuration = 2 * time.Second
	drainTimeout   = time.Second
	waitTimeout    = 30 * time.Second
)

func firstProfile(t *testing.T, c *nmcli.Conn) *connection.Connection {
	t.Helper()
	profiles, err := connection.List(context.Background(), c, false, connection.SortByID)
	if err != nil {
		t.Fatal(err)
	}
	if len(profiles) == 0 {
		t.Skip("no saved connection profiles")
	}
	return profiles[0].Connection
}

// deleteProfiles removes test profiles even when a previous run was
// interrupted. Missing profiles are not an error.
func deleteProfiles(ctx context.Context, c *nmcli.Conn, ids ...string) error {
	for _, id := range ids {
		err := connection.Delete(ctx, c, connection.ByID(id))
		if err != nil && !errors.Is(err, connection.ErrNotFound) {
			return err
		}
	}
	return nil
}

// newTestProfile creates a disposable Ethernet profile and registers cleanup.
func newTestProfile(t *testing.T, c *nmcli.Conn, id, ifname string) *connection.Connection {
	t.Helper()
	ctx := context.Background()
	if err := deleteProfiles(ctx, c, id); err != nil {
		t.Fatal(err)
	}
	profile, err := connection.Add(ctx, c, nmcli.NewEthernetConnection(id, ifname))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := deleteProfiles(context.Background(), c, id); err != nil {
			t.Logf("cleanup of %s failed: %v", id, err)
		}
	})
	return profile
}

func TestConnectionShow(t *testing.T) {
	testutil.Live(t)
	c := testutil.Open(t)
	profile := firstProfile(t, c)
	id, err := profile.ID(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	views, err := connection.List(context.Background(), c, false, connection.SortByID, connection.ByID(id))
	if err != nil {
		t.Fatal(err)
	}
	if len(views) != 1 {
		t.Fatalf("got %d views, want 1", len(views))
	}
	view, err := profile.Profile(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if view.Path != profile.Path || view.Settings == nil {
		t.Fatalf("unexpected profile view: %+v", view)
	}
	if _, err := profile.Filename(context.Background()); err != nil {
		t.Fatal(err)
	}
	if version, err := profile.VersionID(context.Background()); err != nil {
		// VersionId requires NetworkManager 1.44 or newer.
		t.Logf("VersionId unavailable: %v", err)
	} else {
		t.Logf("profile version=%d", version)
	}
	unsaved, err := profile.Unsaved(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	flags, err := profile.Flags(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	connType := "<missing>"
	if section := views[0].Settings["connection"]; section != nil {
		if v, ok := section["type"]; ok {
			if s, ok := v.Value().(string); ok {
				connType = s
			}
		}
	}
	t.Logf("profile %s type=%s active=%d unsaved=%t flags=%#x",
		id, connType, len(views[0].Active), unsaved, uint32(flags))
}

func TestConnectionListOrder(t *testing.T) {
	testutil.Live(t)
	c := testutil.Open(t)
	ctx := context.Background()

	views, err := connection.ListOrder(ctx, c, false, connection.DefaultConnectionOrder())
	if err != nil {
		t.Fatal(err)
	}
	if len(views) == 0 {
		t.Skip("no saved connection profiles")
	}

	seenInactive := false
	for _, view := range views {
		active := len(view.Active) > 0
		if !active {
			seenInactive = true
		} else if seenInactive {
			t.Fatal("active connection sorted after an inactive one")
		}
	}

	// An explicitly requested order is independent of the default.
	views, err = connection.ListOrder(ctx, c, false, []connection.ConnectionOrder{
		{Field: connection.SortByID, Reverse: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(views); i++ {
		prev, err := views[i-1].Connection.ID(ctx)
		if err != nil {
			t.Fatal(err)
		}
		cur, err := views[i].Connection.ID(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if prev < cur {
			t.Fatalf("reverse name order broken: %q before %q", prev, cur)
		}
	}
	t.Logf("ordered %d connection profiles", len(views))
}

func TestConnectionExportImportRoundTrip(t *testing.T) {
	testutil.Live(t)
	c := testutil.Open(t)
	profile := firstProfile(t, c)
	var buf bytes.Buffer
	if err := profile.Export(context.Background(), &buf); err != nil {
		t.Fatal(err)
	}
	settings, err := connection.ImportSettings(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := settings["connection"]; !ok {
		t.Fatal("imported settings have no connection section")
	}
}

func TestConnectionMonitor(t *testing.T) {
	testutil.Live(t)
	c := testutil.Open(t)
	ctx, cancel := context.WithTimeout(context.Background(), listenDuration)
	defer cancel()

	events, errs, err := connection.MonitorConnections(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	<-ctx.Done()

	drainUntilClosed(t, events)
	drainUntilClosed(t, errs)
}

func drainUntilClosed[T any](t *testing.T, ch <-chan T) {
	t.Helper()
	deadline := time.NewTimer(drainTimeout)
	defer deadline.Stop()
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-deadline.C:
			t.Fatal("connection monitor did not stop after context cancellation")
		}
	}
}

func TestConnectionUpDown(t *testing.T) {
	testutil.Destructive(t)
	if testIface == "" {
		t.Skip("set testIface to an interface that is safe to disconnect")
	}
	c := testutil.Open(t)
	ctx := context.Background()

	// With no connection ID, NetworkManager chooses the best profile.
	active, err := connection.Up(ctx, c, connection.ConnectionSelector{},
		connection.ActivationOptions{Interface: testIface, Timeout: waitTimeout},
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("activated %s on %s", active.Path, testIface)

	if err := connection.Down(ctx, c, waitTimeout, connection.ByActivePath(active.Path)); err != nil {
		t.Fatal(err)
	}
}

func TestConnectionEditAndRemoveSetting(t *testing.T) {
	testutil.Destructive(t)
	c := testutil.Open(t)
	ctx := context.Background()
	profile := newTestProfile(t, c, testEditProfileID, "nmcli-test0")

	// Update2 is the non-interactive equivalent of "connection edit".
	version, _ := profile.VersionID(ctx) // VersionId requires NM 1.44+
	if err := connection.Edit(ctx, c, connection.ByID(testEditProfileID),
		connection.Update2ToDisk, version,
		nmcli.SettingChange{Section: "connection", Property: "autoconnect", Value: false},
	); err != nil {
		t.Fatal(err)
	}

	// "connection modify ID remove <setting>".
	if err := connection.Modify(ctx, c, connection.ByID(testEditProfileID),
		nmcli.SettingChange{Section: "ipv6", Property: "method", Value: "manual"},
	); err != nil {
		t.Fatal(err)
	}
	if err := connection.RemoveSetting(ctx, c, connection.ByID(testEditProfileID), "ipv6"); err != nil {
		t.Fatal(err)
	}
	settings, err := profile.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := settings["ipv6"]; ok {
		t.Fatal("ipv6 setting was not removed")
	}

	// The --temporary form only changes the in-memory profile.
	if err := connection.ModifyTemporary(ctx, c, connection.ByID(testEditProfileID),
		nmcli.SettingChange{Section: "ipv6", Property: "method", Value: "manual"},
	); err != nil {
		t.Fatal(err)
	}
	if err := connection.RemoveSettingTemporary(ctx, c, connection.ByID(testEditProfileID), "ipv6"); err != nil {
		t.Fatal(err)
	}
	settings, err = profile.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := settings["ipv6"]; ok {
		t.Fatal("temporary ipv6 setting was not removed")
	}
}

func TestConnectionMigrateLive(t *testing.T) {
	testutil.Destructive(t)
	c := testutil.Open(t)
	ctx := context.Background()
	profile := newTestProfile(t, c, testMigrateProfileID, "nmcli-test0")

	// An empty plugin means the default keyfile plugin.
	if err := connection.Migrate(ctx, c, "", connection.ByID(testMigrateProfileID)); err != nil {
		t.Fatal(err)
	}
	filename, err := profile.Filename(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("migrated %s to keyfile (file=%q)", testMigrateProfileID, filename)
}

func TestConnectionLifecycle(t *testing.T) {
	testutil.Destructive(t)
	c := testutil.Open(t)
	ctx := context.Background()

	// Make the test idempotent after an interrupted previous run. Both names
	// are reserved for this test.
	if err := deleteProfiles(ctx, c, testProfileID, testCloneProfileID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := deleteProfiles(context.Background(), c, testProfileID, testCloneProfileID); err != nil {
			t.Logf("cleanup failed: %v", err)
		}
	})

	profile, err := connection.Add(ctx, c, nmcli.NewEthernetConnection(testProfileID, "nmcli-test0"))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("created profile %s", profile.Path)

	if err := connection.Modify(ctx, c, connection.ByID(testProfileID), nmcli.SettingChange{
		Section: "ipv4", Property: "dns-data", Value: []string{"1.1.1.1"},
	}); err != nil {
		t.Fatal(err)
	}
	clone, err := connection.Clone(ctx, c, connection.ByID(testProfileID), testCloneProfileID, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := connection.Delete(ctx, c, connection.ByPath(clone.Path)); err != nil {
		t.Fatal(err)
	}
}
