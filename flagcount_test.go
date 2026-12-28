// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pflag

import "testing"

func TestFlagCount(t *testing.T) {
	f := NewFlagSet("test", ContinueOnError)

	if got := f.FlagCount(); got != 0 {
		t.Errorf("FlagCount() = %d, want 0", got)
	}

	f.Bool("flag1", false, "flag1 usage")
	f.Bool("flag2", false, "flag2 usage")

	if got := f.FlagCount(); got != 2 {
		t.Errorf("FlagCount() = %d, want 2", got)
	}
}

func TestFlagCountNotAffectedByActual(t *testing.T) {
	f := NewFlagSet("test", ContinueOnError)

	f.Bool("flag1", false, "flag1 usage")

	// Note: flag1 is defined but not parsed/set on the command line,
	// so f.actual stays empty while f.formal has one entry.
	if err := f.Parse([]string{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := f.NFlag(); got != 0 {
		t.Errorf("NFlag() = %d, want 0", got)
	}

	if got := f.FlagCount(); got != 1 {
		t.Errorf("FlagCount() = %d, want 1", got)
	}
}
