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
	"strings"
	"testing"
)

func TestConnDoneClosesOnClose(t *testing.T) {
	c := NewWithObjects(nil, nil)
	select {
	case <-c.Done():
		t.Fatal("Done closed before Close")
	default:
	}
	c.Close()
	select {
	case <-c.Done():
	default:
		t.Fatal("Done not closed after Close")
	}
	c.Close() // idempotent
}

func TestSignalMatchRulesAreScoped(t *testing.T) {
	if len(signalMatchRules) == 0 {
		t.Fatal("no signal match rules")
	}
	for _, rule := range signalMatchRules {
		if !strings.Contains(rule, "sender='"+dbusDest+"'") {
			t.Fatalf("rule is not sender-scoped: %s", rule)
		}
		if !strings.Contains(rule, "path_namespace='"+dbusManagerPath+"'") {
			t.Fatalf("rule is not path-scoped: %s", rule)
		}
		if !strings.Contains(rule, "type='signal'") {
			t.Fatalf("rule is not a signal match: %s", rule)
		}
	}
}
