// Package rbacapp provides RBAC use-cases and API-facing types.
package rbacapp

import (
	"context"

	"rbac/business/domain/rbacbus"
	"rbac/business/types"

	"github.com/google/uuid"
)

// Core holds the business stores required for RBAC use-cases.
type Core struct {
	Roles            rbacbus.RoleStore
	Permissions      rbacbus.PermissionStore
	RolePermissions  rbacbus.RolePermissionStore
}

// CreateRoleInput is the input for creating a role.
type CreateRoleInput struct {
	Name        string
	Description string
}

// CreateRole creates a new role.
func (c *Core) CreateRole(ctx context.Context, in CreateRoleInput) (*rbacbus.Role, error) {
	if in.Name == "" {
		return nil, types.ErrInvalidInput
	}
	role := rbacbus.Role{Name: in.Name, Description: in.Description}
	if err := c.Roles.Create(ctx, role); err != nil {
		return nil, err
	}
	return c.Roles.GetByName(ctx, in.Name)
}

// GetRole returns a role by ID.
func (c *Core) GetRole(ctx context.Context, id uuid.UUID) (*rbacbus.Role, error) {
	return c.Roles.GetByID(ctx, id)
}

// ListRoles returns all roles.
func (c *Core) ListRoles(ctx context.Context) ([]rbacbus.Role, error) {
	return c.Roles.List(ctx)
}

// CreatePermissionInput is the input for creating a permission.
type CreatePermissionInput struct {
	Name     string
	ParentID *uuid.UUID // optional parent for Permission Graph hierarchy
}

// CreatePermission creates a new permission.
func (c *Core) CreatePermission(ctx context.Context, in CreatePermissionInput) (*rbacbus.Permission, error) {
	if in.Name == "" {
		return nil, types.ErrInvalidInput
	}
	perm := rbacbus.Permission{Name: in.Name, ParentID: in.ParentID}
	if err := c.Permissions.Create(ctx, perm); err != nil {
		return nil, err
	}
	return c.Permissions.GetByName(ctx, in.Name)
}

// ListPermissions returns all permissions.
func (c *Core) ListPermissions(ctx context.Context) ([]rbacbus.Permission, error) {
	return c.Permissions.List(ctx)
}

// AssignPermissionInput is the input for assigning a permission to a role.
type AssignPermissionInput struct {
	RoleID       uuid.UUID
	PermissionID uuid.UUID
}

// AssignPermission assigns a permission to a role.
func (c *Core) AssignPermission(ctx context.Context, in AssignPermissionInput) error {
	return c.RolePermissions.Assign(ctx, in.RoleID, in.PermissionID)
}

// RevokePermission revokes a permission from a role.
func (c *Core) RevokePermission(ctx context.Context, roleID, permissionID uuid.UUID) error {
	return c.RolePermissions.Revoke(ctx, roleID, permissionID)
}

// ListPermissionsForRole returns all permissions assigned to a role.
func (c *Core) ListPermissionsForRole(ctx context.Context, roleID uuid.UUID) ([]rbacbus.Permission, error) {
	return c.RolePermissions.ListByRole(ctx, roleID)
}

// CheckPermission returns true if the role has the given permission.
func (c *Core) CheckPermission(ctx context.Context, roleID uuid.UUID, permissionName string) (bool, error) {
	return c.RolePermissions.HasPermission(ctx, roleID, permissionName)
}

// AuthorizationService returns the authorization facade (Permission Graph + Policy Evaluation + Strategy + Runtime Context).
func (c *Core) AuthorizationService() *AuthorizationService {
	return NewAuthorizationService(c.Permissions, c.RolePermissions)
}

// Authorize checks if the request is allowed using the full pipeline: Runtime Context → Permission Graph → Policy Evaluation → Decision Strategy.
func (c *Core) Authorize(ctx context.Context, req AuthzRequest) (allowed bool, err error) {
	return c.AuthorizationService().Authorize(ctx, req)
}
