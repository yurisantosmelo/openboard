package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestLabelIDAndRefParsers(t *testing.T) {
	id, err := ParseLabelID("88888888-8888-8888-8888-888888888881")
	if err != nil || id == "" {
		t.Fatalf("ParseLabelID valid = %q, %v", id, err)
	}
	if _, err := ParseLabelID("bad"); !errors.Is(err, ErrLabelNotFound) {
		t.Errorf("ParseLabelID invalid = %v; want ErrLabelNotFound", err)
	}
	if _, err := ParseLabelRef("bad"); !errors.Is(err, ErrInvalidLabelRef) {
		t.Errorf("ParseLabelRef invalid = %v; want ErrInvalidLabelRef", err)
	}
}

func TestLabelNameAndColorParsers(t *testing.T) {
	if name, err := ParseLabelName("  backend  "); err != nil || name != "backend" {
		t.Fatalf("ParseLabelName valid = %q, %v", name, err)
	}
	if _, err := ParseLabelName("   "); !errors.Is(err, ErrInvalidLabelName) {
		t.Errorf("ParseLabelName blank = %v; want ErrInvalidLabelName", err)
	}
	if _, err := ParseLabelName(strings.Repeat("a", 65)); !errors.Is(err, ErrInvalidLabelName) {
		t.Errorf("ParseLabelName too long = %v; want ErrInvalidLabelName", err)
	}
	if c, err := ParseOptionalLabelColor(""); err != nil || c != "#64748b" {
		t.Fatalf("ParseOptionalLabelColor default = %q, %v", c, err)
	}
	if c, err := ParseLabelColor(" #AA00FF "); err != nil || c != "#aa00ff" {
		t.Fatalf("ParseLabelColor valid = %q, %v", c, err)
	}
	if _, err := ParseLabelColor("red"); !errors.Is(err, ErrInvalidLabelColor) {
		t.Errorf("ParseLabelColor invalid = %v; want ErrInvalidLabelColor", err)
	}
}
