package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestModuleIDAndNameParsers(t *testing.T) {
	if id, err := ParseModuleID("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbb1"); err != nil || id == "" {
		t.Fatalf("ParseModuleID valid = %q, %v", id, err)
	}
	if _, err := ParseModuleID("bad"); !errors.Is(err, ErrModuleNotFound) {
		t.Errorf("ParseModuleID invalid = %v", err)
	}
	if _, err := ParseModuleRef("bad"); !errors.Is(err, ErrInvalidModuleRef) {
		t.Errorf("ParseModuleRef invalid = %v", err)
	}
	if name, err := ParseModuleName("  Auth Core  "); err != nil || name != "Auth Core" {
		t.Fatalf("ParseModuleName valid = %q, %v", name, err)
	}
	if _, err := ParseModuleName("   "); !errors.Is(err, ErrInvalidModuleName) {
		t.Errorf("ParseModuleName blank = %v", err)
	}
	if _, err := ParseModuleName(strings.Repeat("m", 101)); !errors.Is(err, ErrInvalidModuleName) {
		t.Errorf("ParseModuleName oversized = %v", err)
	}
}

func TestModuleStatusAndDateParsers(t *testing.T) {
	if st, err := ParseOptionalModuleStatus(""); err != nil || st != ModuleStatusPlanned {
		t.Fatalf("default status = %q, %v", st, err)
	}
	for _, raw := range []string{"planned", "in_progress", "paused", "completed", "cancelled"} {
		if _, err := ParseModuleStatus(raw); err != nil {
			t.Errorf("ParseModuleStatus(%q) = %v", raw, err)
		}
	}
	if _, err := ParseModuleStatus("unknown"); !errors.Is(err, ErrInvalidModuleStatus) {
		t.Errorf("invalid status = %v", err)
	}
	startRaw, targetRaw := "2026-11-01", "2026-11-30"
	start, err := ParseOptionalModuleDate(&startRaw)
	if err != nil {
		t.Fatalf("start parse: %v", err)
	}
	target, err := ParseOptionalModuleDate(&targetRaw)
	if err != nil {
		t.Fatalf("target parse: %v", err)
	}
	if err := ValidateModuleDates(start, target); err != nil {
		t.Errorf("valid dates = %v", err)
	}
	if err := ValidateModuleDates(target, start); !errors.Is(err, ErrInvalidModuleDates) {
		t.Errorf("inverted dates = %v", err)
	}
}
