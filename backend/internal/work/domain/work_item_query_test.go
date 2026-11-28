package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestParseOptionalDateAndValidation(t *testing.T) {
	rawStart := "2026-11-01"
	rawDue := "2026-11-15"
	start, err := ParseOptionalDate(&rawStart)
	if err != nil || start == nil || *FormatOptionalDate(start) != rawStart {
		t.Fatalf("ParseOptionalDate(start) = %v, %v", start, err)
	}
	due, err := ParseOptionalDate(&rawDue)
	if err != nil || due == nil {
		t.Fatalf("ParseOptionalDate(due) = %v, %v", due, err)
	}
	if err := ValidateWorkItemDates(start, due); err != nil {
		t.Fatalf("ValidateWorkItemDates valid = %v", err)
	}
	if err := ValidateWorkItemDates(due, start); !errors.Is(err, ErrInvalidWorkItemDates) {
		t.Errorf("ValidateWorkItemDates inverted = %v; want ErrInvalidWorkItemDates", err)
	}
	bad := "15/11/2026"
	if _, err := ParseOptionalDate(&bad); !errors.Is(err, ErrInvalidWorkItemDates) {
		t.Errorf("ParseOptionalDate invalid = %v; want ErrInvalidWorkItemDates", err)
	}
	if got := FormatOptionalDate(nil); got != nil {
		t.Errorf("FormatOptionalDate(nil) = %v; want nil", got)
	}
}

func TestParseWorkItemSortBy(t *testing.T) {
	cases := []struct {
		raw  string
		want WorkItemSortBy
	}{
		{"", SortByPosition},
		{"position", SortByPosition},
		{"created_at", SortByCreatedAt},
		{"updated_at", SortByUpdatedAt},
		{"priority", SortByPriority},
		{"title", SortByTitle},
		{"due_date", SortByDueDate},
	}
	for _, tc := range cases {
		got, err := ParseWorkItemSortBy(tc.raw)
		if err != nil || got != tc.want {
			t.Errorf("ParseWorkItemSortBy(%q) = %q, %v; want %q", tc.raw, got, err, tc.want)
		}
	}
	if _, err := ParseWorkItemSortBy("secret_col"); !errors.Is(err, ErrInvalidSortBy) {
		t.Errorf("invalid sort_by = %v; want ErrInvalidSortBy", err)
	}
}

func TestParseSortOrderAndSearch(t *testing.T) {
	if got, err := ParseSortOrder("", SortByCreatedAt); err != nil || got != SortOrderDesc {
		t.Errorf("default created_at order = %q, %v; want desc", got, err)
	}
	if got, err := ParseSortOrder("", SortByPosition); err != nil || got != SortOrderAsc {
		t.Errorf("default position order = %q, %v; want asc", got, err)
	}
	if _, err := ParseSortOrder("sideways", SortByTitle); !errors.Is(err, ErrInvalidSortOrder) {
		t.Errorf("invalid sort_order = %v; want ErrInvalidSortOrder", err)
	}
	if q, err := ParseSearchQuery("  auth flow  "); err != nil || q != "auth flow" {
		t.Errorf("ParseSearchQuery = %q, %v", q, err)
	}
	if _, err := ParseSearchQuery(strings.Repeat("x", 201)); !errors.Is(err, ErrInvalidSearch) {
		t.Errorf("oversized search = %v; want ErrInvalidSearch", err)
	}
}
