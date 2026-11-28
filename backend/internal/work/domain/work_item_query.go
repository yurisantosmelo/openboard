package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const maxSearchLength = 200

var (
	// ErrInvalidWorkItemDates reports malformed YYYY-MM-DD dates or due_date earlier than start_date.
	ErrInvalidWorkItemDates = errors.New("dates must use YYYY-MM-DD with due_date on or after start_date")
	// ErrInvalidSortBy reports an unsupported sort_by field on Work Items.
	ErrInvalidSortBy = errors.New("sort_by must be position, created_at, updated_at, priority, title or due_date")
	// ErrInvalidSortOrder reports a sort_order other than asc or desc.
	ErrInvalidSortOrder = errors.New("sort_order must be asc or desc")
	// ErrInvalidSearch reports an oversized search query.
	ErrInvalidSearch = errors.New("search must be at most 200 characters")
)

// WorkItemSortBy names an allowed sorting column for Work Item collections (api.md).
type WorkItemSortBy string

// Allowed WorkItemSortBy values.
const (
	SortByPosition  WorkItemSortBy = "position"
	SortByCreatedAt WorkItemSortBy = "created_at"
	SortByUpdatedAt WorkItemSortBy = "updated_at"
	SortByPriority  WorkItemSortBy = "priority"
	SortByTitle     WorkItemSortBy = "title"
	SortByDueDate   WorkItemSortBy = "due_date"
)

// SortOrder names an ascending or descending collection sort direction (api.md).
type SortOrder string

// Allowed SortOrder values.
const (
	SortOrderAsc  SortOrder = "asc"
	SortOrderDesc SortOrder = "desc"
)

// ParseOptionalDate parses an optional YYYY-MM-DD string into a UTC midnight time.
func ParseOptionalDate(raw *string) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	t, err := time.Parse(time.DateOnly, strings.TrimSpace(*raw))
	if err != nil {
		return nil, ErrInvalidWorkItemDates
	}
	utc := t.UTC()
	return &utc, nil
}

// ParseDateString parses a non-empty YYYY-MM-DD query date string.
func ParseDateString(raw string) (*time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	return ParseOptionalDate(&trimmed)
}

// ValidateWorkItemDates checks that dueDate is on or after startDate when both are set.
func ValidateWorkItemDates(startDate, dueDate *time.Time) error {
	if startDate != nil && dueDate != nil && dueDate.Before(*startDate) {
		return ErrInvalidWorkItemDates
	}
	return nil
}

// FormatOptionalDate formats an optional date as YYYY-MM-DD or returns nil.
func FormatOptionalDate(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.UTC().Format(time.DateOnly)
	return &s
}

// ParseWorkItemSortBy validates a Work Item sort_by query parameter.
func ParseWorkItemSortBy(raw string) (WorkItemSortBy, error) {
	switch WorkItemSortBy(strings.ToLower(strings.TrimSpace(raw))) {
	case "", SortByPosition:
		return SortByPosition, nil
	case SortByCreatedAt:
		return SortByCreatedAt, nil
	case SortByUpdatedAt:
		return SortByUpdatedAt, nil
	case SortByPriority:
		return SortByPriority, nil
	case SortByTitle:
		return SortByTitle, nil
	case SortByDueDate:
		return SortByDueDate, nil
	default:
		return "", ErrInvalidSortBy
	}
}

// ParseSortOrder validates an optional asc/desc sort_order parameter, defaulting
// based on sortBy when omitted.
func ParseSortOrder(raw string, sortBy WorkItemSortBy) (SortOrder, error) {
	switch SortOrder(strings.ToLower(strings.TrimSpace(raw))) {
	case "":
		if sortBy == SortByCreatedAt || sortBy == SortByUpdatedAt {
			return SortOrderDesc, nil
		}
		return SortOrderAsc, nil
	case SortOrderAsc:
		return SortOrderAsc, nil
	case SortOrderDesc:
		return SortOrderDesc, nil
	default:
		return "", ErrInvalidSortOrder
	}
}

// ParseSearchQuery trims a search query and enforces its maximum length.
func ParseSearchQuery(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > maxSearchLength {
		return "", ErrInvalidSearch
	}
	return trimmed, nil
}
