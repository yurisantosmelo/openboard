package application

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/elyosemite/openboard/backend/internal/work/domain"
)

// ModuleReader looks up Modules when validating Work Item module_id references.
type ModuleReader interface {
	Find(ctx context.Context, projectID domain.ProjectID, id domain.ModuleID) (domain.Module, error)
}

// NewModule holds validated fields to create a Project Module.
type NewModule struct {
	ProjectID   domain.ProjectID
	Name        string
	Description string
	Status      domain.ModuleStatus
	StartDate   *time.Time
	TargetDate  *time.Time
}

// ModuleUpdate holds validated fields to update a Project Module.
type ModuleUpdate struct {
	ProjectID   domain.ProjectID
	ID          domain.ModuleID
	Name        string
	Description string
	Status      domain.ModuleStatus
	StartDate   *time.Time
	TargetDate  *time.Time
}

// ModuleRepository stores Project Modules.
type ModuleRepository interface {
	ModuleReader
	List(ctx context.Context, projectID domain.ProjectID) ([]domain.Module, error)
	Create(ctx context.Context, in NewModule) (domain.Module, error)
	Update(ctx context.Context, in ModuleUpdate) (domain.Module, error)
	Delete(ctx context.Context, projectID domain.ProjectID, id domain.ModuleID) error
}

// CreateModuleInput is the raw request to create a Module in a Project.
type CreateModuleInput struct {
	ProjectID   string
	Name        string
	Description string
	Status      string
	StartDate   *string
	TargetDate  *string
}

// UpdateModuleInput is the raw request to update a Project Module.
type UpdateModuleInput struct {
	ProjectID   string
	ModuleID    string
	Name        *string
	Description *string
	Status      *string
	StartDate   Optional[string]
	TargetDate  Optional[string]
}

// ModuleService runs Project Module CRUD use cases.
type ModuleService struct {
	projects   ProjectRepository
	modules    ModuleRepository
	workspaces WorkspaceAccessChecker
}

// NewModuleService builds a ModuleService.
func NewModuleService(projects ProjectRepository, modules ModuleRepository, workspaces WorkspaceAccessChecker) *ModuleService {
	return &ModuleService{projects: projects, modules: modules, workspaces: workspaces}
}

// ListModules returns all Modules of a Project ordered by name.
func (s *ModuleService) ListModules(ctx context.Context, actor domain.Actor, rawProjectID string) ([]domain.Module, error) {
	project, err := s.projectForViewer(ctx, actor, rawProjectID)
	if err != nil {
		return nil, err
	}
	return s.modules.List(ctx, project.ID)
}

// GetModule returns one Module inside a Project the Actor can see.
func (s *ModuleService) GetModule(ctx context.Context, actor domain.Actor, rawProjectID, rawModuleID string) (domain.Module, error) {
	project, err := s.projectForViewer(ctx, actor, rawProjectID)
	if err != nil {
		return domain.Module{}, err
	}
	moduleID, err := domain.ParseModuleID(rawModuleID)
	if err != nil {
		return domain.Module{}, err
	}
	return s.modules.Find(ctx, project.ID, moduleID)
}

// CreateModule adds a new Module to a Project.
func (s *ModuleService) CreateModule(ctx context.Context, actor domain.Actor, in CreateModuleInput) (domain.Module, error) {
	project, err := s.projectForWriter(ctx, actor, in.ProjectID)
	if err != nil {
		return domain.Module{}, err
	}
	name, nameErr := domain.ParseModuleName(in.Name)
	status, statusErr := domain.ParseOptionalModuleStatus(in.Status)
	start, target, dateErr := parseModuleDates(in.StartDate, in.TargetDate)
	if err := errors.Join(nameErr, statusErr, dateErr); err != nil {
		return domain.Module{}, err
	}
	return s.modules.Create(ctx, NewModule{
		ProjectID:   project.ID,
		Name:        name,
		Description: strings.TrimSpace(in.Description),
		Status:      status,
		StartDate:   start,
		TargetDate:  target,
	})
}

// UpdateModule modifies a Project Module.
func (s *ModuleService) UpdateModule(ctx context.Context, actor domain.Actor, in UpdateModuleInput) (domain.Module, error) {
	project, err := s.projectForWriter(ctx, actor, in.ProjectID)
	if err != nil {
		return domain.Module{}, err
	}
	moduleID, err := domain.ParseModuleID(in.ModuleID)
	if err != nil {
		return domain.Module{}, err
	}
	current, err := s.modules.Find(ctx, project.ID, moduleID)
	if err != nil {
		return domain.Module{}, err
	}
	next, err := resolveModuleUpdate(current, in)
	if err != nil {
		return domain.Module{}, err
	}
	return s.modules.Update(ctx, next)
}

// DeleteModule removes a Project Module; associated Work Items keep existing with module_id cleared.
func (s *ModuleService) DeleteModule(ctx context.Context, actor domain.Actor, rawProjectID, rawModuleID string) error {
	project, err := s.projectForWriter(ctx, actor, rawProjectID)
	if err != nil {
		return err
	}
	moduleID, err := domain.ParseModuleID(rawModuleID)
	if err != nil {
		return err
	}
	return s.modules.Delete(ctx, project.ID, moduleID)
}

func parseModuleDates(rawStart, rawTarget *string) (*time.Time, *time.Time, error) {
	start, err1 := domain.ParseOptionalModuleDate(rawStart)
	target, err2 := domain.ParseOptionalModuleDate(rawTarget)
	if err := errors.Join(err1, err2); err != nil {
		return nil, nil, err
	}
	if err := domain.ValidateModuleDates(start, target); err != nil {
		return nil, nil, err
	}
	return start, target, nil
}

func resolveModuleUpdate(current domain.Module, in UpdateModuleInput) (ModuleUpdate, error) {
	next := ModuleUpdate{
		ProjectID:   current.ProjectID,
		ID:          current.ID,
		Name:        current.Name,
		Description: current.Description,
		Status:      current.Status,
		StartDate:   current.StartDate,
		TargetDate:  current.TargetDate,
	}
	if in.Description != nil {
		next.Description = strings.TrimSpace(*in.Description)
	}
	return next, errors.Join(
		applyModuleName(&next, in.Name),
		applyModuleStatus(&next, in.Status),
		applyModuleDates(&next, in.StartDate, in.TargetDate),
	)
}

func applyModuleName(next *ModuleUpdate, raw *string) error {
	if raw == nil {
		return nil
	}
	name, err := domain.ParseModuleName(*raw)
	if err == nil {
		next.Name = name
	}
	return err
}

func applyModuleStatus(next *ModuleUpdate, raw *string) error {
	if raw == nil {
		return nil
	}
	st, err := domain.ParseModuleStatus(*raw)
	if err == nil {
		next.Status = st
	}
	return err
}

func applyModuleDates(next *ModuleUpdate, rawStart, rawTarget Optional[string]) error {
	var startErr, targetErr error
	if rawStart.Set {
		d, err := domain.ParseOptionalModuleDate(rawStart.Value)
		startErr = err
		if err == nil {
			next.StartDate = d
		}
	}
	if rawTarget.Set {
		d, err := domain.ParseOptionalModuleDate(rawTarget.Value)
		targetErr = err
		if err == nil {
			next.TargetDate = d
		}
	}
	if err := errors.Join(startErr, targetErr); err != nil {
		return err
	}
	return domain.ValidateModuleDates(next.StartDate, next.TargetDate)
}

func (s *ModuleService) projectForViewer(ctx context.Context, actor domain.Actor, rawProjectID string) (domain.Project, error) {
	projectID, err := domain.ParseProjectID(rawProjectID)
	if err != nil {
		return domain.Project{}, err
	}
	project, err := s.projects.Find(ctx, projectID)
	if err != nil {
		return domain.Project{}, err
	}
	access, err := s.workspaces.Access(ctx, actor, project.WorkspaceID)
	if errors.Is(err, domain.ErrWorkspaceNotFound) {
		return domain.Project{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Project{}, err
	}
	project.ViewerRole = access.Role
	project.WorkspaceArchived = access.Archived
	return project, nil
}

func (s *ModuleService) projectForWriter(ctx context.Context, actor domain.Actor, rawProjectID string) (domain.Project, error) {
	project, err := s.projectForViewer(ctx, actor, rawProjectID)
	if err != nil {
		return domain.Project{}, err
	}
	if !project.ViewerRole.CanWriteWorkItems() {
		return domain.Project{}, domain.ErrForbidden
	}
	if project.IsReadOnly() {
		return domain.Project{}, domain.ErrProjectReadOnly
	}
	return project, nil
}
