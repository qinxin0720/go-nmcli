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

package networking_test

import (
	"context"
	"testing"

	"github.com/qinxin0720/go-nmcli/internal/testutil"
	"github.com/qinxin0720/go-nmcli/networking"
)

func TestNetworkingReadOnly(t *testing.T) {
	testutil.Live(t)
	c := testutil.Open(t)
	ctx := context.Background()

	if _, err := networking.Enabled(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := networking.ConnectivityState(ctx, c); err != nil {
		t.Fatal(err)
	}
}
