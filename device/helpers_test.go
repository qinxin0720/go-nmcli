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

import (
	"context"
	"testing"
	"time"
)

func TestDeadlineTimeout(t *testing.T) {
	if got := deadlineTimeout(context.Background(), 7*time.Second); got != 7*time.Second {
		t.Fatalf("no deadline: got %s, want 7s", got)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if got := deadlineTimeout(ctx, 30*time.Second); got > 2*time.Second || got <= 0 {
		t.Fatalf("with deadline: got %s, want <=2s", got)
	}
}
