package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const maxModuleNameLength = 100

var (
	// ErrModuleNotFound reports a Module that does not exist inside the Project.
	ErrModuleNotFound = errors.New("module not found")
	// ErrModuleNameInUse reports another Module in the same Project with the same name.
	ErrModuleNameInUse = errors.New("a module with this name already exists in this project")
	// ErrInvalidModuleName reports a blank or oversized Module name.
	ErrInvalidModuleName = errors.New("module name must be 1-100 characters and not blank")
	// ErrInvalidModuleStatus reports an unknown Module status.
	ErrInvalidModuleStatus = errors.New("module status must be planned, in_progress, paused, completed or cancelled")
	// ErrInvalidModuleDates reports malformed Module dates or target_date earlier than start_date.
	ErrInvalidModuleDates = errors.New("module dates must use YYYY-MM-DD with target_date on or after start_date")
	// ErrInvalidModuleRef reports a malformed or foreign Module reference on a Work Item or filter.
	ErrInvalidModuleRef = errors.New("module must belong to this project")
)

// ModuleID identifies a Module inside a Project.
type ModuleID string

// ModuleStatus tracks the high-level lifecycle state of a Project Module.
type ModuleStatus string

// Supported ModuleStatus values.
const (
	ModuleStatusPlanned    ModuleStatus = "planned"
	ModuleStatusInProgress ModuleStatus = "in_progress"
	ModuleStatusPaused     ModuleStatus = "paused"
	ModuleStatusCompleted  ModuleStatus = "completed"
	ModuleStatusCancelled  ModuleStatus = "cancelled"
)

// Module groups related Work Items into a logical unit inside one Project.
type Module struct {
	ID          ModuleID
	ProjectID   ProjectID
	Name        string
	Description string
	Status      ModuleStatus
	StartDate   *time.Time
	TargetDate  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ParseModuleID normalizes a Module path ID; non-UUID values name no Module.
func ParseModuleID(raw string) (ModuleID, error) {
	id, ok := parseUUID(raw)
	if !ok {
		return "", ErrModuleNotFound
	}
	return ModuleID(id), nil
}

// ParseModuleRef parses a Module UUID reference from Work Item input or filters.
func ParseModuleRef(raw string) (ModuleID, error) {
	id, ok := parseUUID(raw)
	if !ok {
		return "", ErrInvalidModuleRef
	}
	return ModuleID(id), nil
}

// ParseModuleName trims a Module name and verifies it is 1-100 non-blank characters.
func ParseModuleName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" || utf8.RuneCountInString(name) > maxModuleNameLength {
		return "", ErrInvalidModuleName
	}
	return name, nil
}

// ParseModuleStatus validates a Module status value.
func ParseModuleStatus(raw string) (ModuleStatus, error) {
	switch ModuleStatus(strings.ToLower(strings.TrimSpace(raw))) {
	case ModuleStatusPlanned:
		return ModuleStatusPlanned, nil
	case ModuleStatusInProgress:
		return ModuleStatusInProgress, nil
	case ModuleStatusPaused:
		return ModuleStatusPaused, nil
	case ModuleStatusCompleted:
		return ModuleStatusCompleted, nil
	case ModuleStatusCancelled:
		return ModuleStatusCancelled, nil
	default:
		return "", ErrInvalidModuleStatus
	}
}

// ParseOptionalModuleStatus defaults blank input to ModuleStatusPlanned.
func ParseOptionalModuleStatus(raw string) (ModuleStatus, error) {
	if strings.TrimSpace(raw) == "" {
		return ModuleStatusPlanned, nil
	}
	return ParseModuleStatus(raw)
}

// ParseOptionalModuleDate parses an optional YYYY-MM-DD date string for a Module.
func ParseOptionalModuleDate(raw *string) (*time.Time, error) {
	d, err := ParseOptionalDate(raw)
	if err != nil {
		return nil, ErrInvalidModuleDates
	}
	return d, nil
}

// ValidateModuleDates checks that targetDate is on or after startDate when both are present.
func ValidateModuleDates(startDate, targetDate *time.Time) error {
	if startDate != nil && targetDate != nil && targetDate.Before(*startDate) {
		return ErrInvalidModuleDates
	}
	return nil
}
