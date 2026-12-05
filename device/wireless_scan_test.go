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

package device

import "testing"

func TestScanRequestOptions(t *testing.T) {
	if got := scanRequestOptions(ScanOptions{}); got != nil {
		t.Fatalf("empty options = %v, want nil", got)
	}

	opts := scanRequestOptions(ScanOptions{SSIDs: []string{"one", "two"}})
	v, ok := opts["ssids"]
	if !ok {
		t.Fatal("ssids option missing")
	}
	ssids, err := variantAs[[][]byte](v)
	if err != nil {
		t.Fatal(err)
	}
	if len(ssids) != 2 || string(ssids[0]) != "one" || string(ssids[1]) != "two" {
		t.Fatalf("ssids = %q, want [one two]", ssids)
	}
}
