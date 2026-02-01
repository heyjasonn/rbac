// Package rbacapp: Authorization Service (Facade).
// Single entry point that orchestrates Permission Graph, Policy Evaluation, Decision Strategy, and Runtime Context.
package rbacapp

import (
	"context"

	"rbac/business/domain/rbacbus"
	"rbac/business/types"

	"github.com/google/uuid"
)

// AuthzRequest is the input for an authorization check.
type AuthzRequest struct {
	SubjectID  uuid.UUID   // user or principal
	RoleIDs    []uuid.UUID // roles for this request
	Resource   string      // e.g. "orders", "users"
	Action     string      // e.g. "read", "write"
	Attributes map[string]string
}

// AuthorizationService is the Facade over Permission Graph, Policy Evaluation, and Decision Strategies.
// It builds Runtime Context (Flyweight), loads the Permission Graph (Composite), runs Policy Evaluation (Visitor)
// with the configured Decision Strategy, and returns allow/deny.
type AuthorizationService struct {
	Permissions     rbacbus.PermissionStore
	RolePermissions rbacbus.RolePermissionStore
	Strategy        rbacbus.DecisionStrategy
}

// NewAuthorizationService creates an authorization service with the default RoleCheckStrategy.
func NewAuthorizationService(perms rbacbus.PermissionStore, rolePerms rbacbus.RolePermissionStore) *AuthorizationService {
	return &AuthorizationService{
		Permissions:     perms,
		RolePermissions: rolePerms,
		Strategy:       rbacbus.RoleCheckStrategy{},
	}
}

// Authorize evaluates the request through the graph and strategy pipeline.
// Flow: Request → Runtime Context (Flyweight) → Permission Graph (Composite) →
//       Policy Evaluation (Visitor) → Decision Strategy → allowed.
func (s *AuthorizationService) Authorize(ctx context.Context, req AuthzRequest) (allowed bool, err error) {
	if req.Resource == "" {
		return false, types.ErrInvalidInput
	}
	runtime := rbacbus.NewRuntimeContext(req.SubjectID, req.RoleIDs, req.Resource, req.Action, req.Attributes)
	permissions, err := s.Permissions.List(ctx)
	if err != nil {
		return false, err
	}
	graph := rbacbus.BuildGraphFromPermissions(permissions)
	hasPermission := func(ctx context.Context, roleID uuid.UUID, permName string) (bool, error) {
		return s.RolePermissions.HasPermission(ctx, roleID, permName)
	}
	evaluator := rbacbus.NewPolicyEvaluator(ctx, runtime, s.Strategy, hasPermission)
	if err := graph.Accept(evaluator); err != nil {
		return false, err
	}
	return evaluator.Result(), nil
}

// WithStrategy returns a copy of the service with a different decision strategy.
func (s *AuthorizationService) WithStrategy(strategy rbacbus.DecisionStrategy) *AuthorizationService {
	return &AuthorizationService{
		Permissions:     s.Permissions,
		RolePermissions: s.RolePermissions,
		Strategy:       strategy,
	}
}
