package domain

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxLabelNameLength = 64
	defaultLabelColor  = "#64748b"
)

var (
	hexColorPattern = regexp.MustCompile(`^#[0-9a-f]{6}$`)

	// ErrLabelNotFound reports a Label that does not exist inside the Project.
	ErrLabelNotFound = errors.New("label not found")
	// ErrLabelNameInUse reports another Label in the same Project with the same name.
	ErrLabelNameInUse = errors.New("a label with this name already exists in this project")
	// ErrInvalidLabelName reports a blank or oversized Label name.
	ErrInvalidLabelName = errors.New("label name must be 1-64 characters and not blank")
	// ErrInvalidLabelColor reports a Label color that is not a #RRGGBB hex string.
	ErrInvalidLabelColor = errors.New("label color must be a 6-digit hex color like #64748b")
	// ErrInvalidLabelRef reports a malformed or foreign Label reference.
	ErrInvalidLabelRef = errors.New("label must belong to this project")
	// ErrWorkItemLabelExists reports an attempt to attach the same Label twice to a Work Item.
	ErrWorkItemLabelExists = errors.New("label is already attached to this work item")
)

// LabelID identifies a Label inside a Project.
type LabelID string

// Label is a reusable Project-scoped tag that can be attached to Work Items.
type Label struct {
	ID        LabelID
	ProjectID ProjectID
	Name      string
	Color     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ParseLabelID normalizes a Label path ID; non-UUID values name no Label.
func ParseLabelID(raw string) (LabelID, error) {
	id, ok := parseUUID(raw)
	if !ok {
		return "", ErrLabelNotFound
	}
	return LabelID(id), nil
}

// ParseLabelRef parses a Label UUID supplied in a request body or filter query.
func ParseLabelRef(raw string) (LabelID, error) {
	id, ok := parseUUID(raw)
	if !ok {
		return "", ErrInvalidLabelRef
	}
	return LabelID(id), nil
}

// ParseLabelName trims a Label name and verifies it is 1-64 non-blank characters.
func ParseLabelName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || utf8.RuneCountInString(name) > maxLabelNameLength {
		return "", ErrInvalidLabelName
	}
	return name, nil
}

// ParseOptionalLabelColor defaults blank input to #64748b and normalizes hex colors to lowercase.
func ParseOptionalLabelColor(raw string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" {
		return defaultLabelColor, nil
	}
	return ParseLabelColor(trimmed)
}

// ParseLabelColor validates and normalizes a #RRGGBB hex color string.
func ParseLabelColor(raw string) (string, error) {
	c := strings.ToLower(strings.TrimSpace(raw))
	if !hexColorPattern.MatchString(c) {
		return "", ErrInvalidLabelColor
	}
	return c, nil
}
