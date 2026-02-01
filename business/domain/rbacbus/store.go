// Package rbacbus provides core RBAC domain types and storage interfaces.
package rbacbus

import (
	"context"

	"github.com/google/uuid"
)

// Role represents a role in the system.
type Role struct {
	ID          uuid.UUID
	Name        string
	Description string
}

// Permission represents a permission (e.g. resource:action).
// ParentID is optional; non-nil builds a hierarchy for the Permission Graph (Composite).
type Permission struct {
	ID       uuid.UUID
	Name     string
	ParentID *uuid.UUID // optional parent for graph hierarchy
}

// RolePermission binds a permission to a role.
type RolePermission struct {
	RoleID       uuid.UUID
	PermissionID uuid.UUID
}

// RoleStore defines persistence for roles.
type RoleStore interface {
	Create(ctx context.Context, role Role) error
	GetByID(ctx context.Context, id uuid.UUID) (*Role, error)
	GetByName(ctx context.Context, name string) (*Role, error)
	List(ctx context.Context) ([]Role, error)
	Update(ctx context.Context, role Role) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// PermissionStore defines persistence for permissions.
type PermissionStore interface {
	Create(ctx context.Context, perm Permission) error
	GetByID(ctx context.Context, id uuid.UUID) (*Permission, error)
	GetByName(ctx context.Context, name string) (*Permission, error)
	List(ctx context.Context) ([]Permission, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// RolePermissionStore defines persistence for role-permission bindings.
type RolePermissionStore interface {
	Assign(ctx context.Context, roleID, permissionID uuid.UUID) error
	Revoke(ctx context.Context, roleID, permissionID uuid.UUID) error
	ListByRole(ctx context.Context, roleID uuid.UUID) ([]Permission, error)
	HasPermission(ctx context.Context, roleID uuid.UUID, permissionName string) (bool, error)
}
