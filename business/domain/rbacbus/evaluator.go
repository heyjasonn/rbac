// Package rbacbus: Policy Evaluation (Visitor).
// Visits the permission graph and uses a decision strategy to produce allow/deny.
package rbacbus

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// PolicyEvaluator implements GraphVisitor and evaluates policy using a DecisionStrategy.
// It checks whether the runtime context's roles have the requested resource:action permission.
type PolicyEvaluator struct {
	ctx      context.Context
	runtime  *RuntimeContext
	strategy DecisionStrategy
	// hasPermission checks if roleID has permission permName (e.g. from RolePermissionStore).
	hasPermission func(ctx context.Context, roleID uuid.UUID, permName string) (bool, error)
	// requestedPermission is resource:action from runtime context, used to match nodes.
	requestedPermission string
	// result is set when a matching permission is allowed by the strategy.
	result bool
}

// NewPolicyEvaluator creates an evaluator that uses the given strategy and runtime context.
func NewPolicyEvaluator(
	ctx context.Context,
	runtime *RuntimeContext,
	strategy DecisionStrategy,
	hasPermission func(context.Context, uuid.UUID, string) (bool, error),
) *PolicyEvaluator {
	requested := runtime.Resource
	if runtime.Action != "" {
		requested = runtime.Resource + ":" + runtime.Action
	}
	return &PolicyEvaluator{
		ctx:                 ctx,
		runtime:             runtime,
		strategy:             strategy,
		hasPermission:        hasPermission,
		requestedPermission: requested,
		result:               false,
	}
}

// VisitNode implements GraphVisitor. It evaluates the node's permission against the strategy.
func (e *PolicyEvaluator) VisitNode(node PermissionNode) (stop bool, err error) {
	perm := node.Permission()
	hasDirectGrant := false
	for _, roleID := range e.runtime.RoleIDs {
		ok, err := e.hasPermission(e.ctx, roleID, perm.Name)
		if err != nil {
			return true, fmt.Errorf("check permission: %w", err)
		}
		if ok {
			hasDirectGrant = true
			break
		}
	}
	roleHasPermission := func(roleID uuid.UUID, permName string) bool {
		ok, _ := e.hasPermission(e.ctx, roleID, permName)
		return ok
	}
	decision := e.strategy.Decide(e.runtime, perm, hasDirectGrant, roleHasPermission)
	if !decision.Bool() {
		return false, nil
	}
	if e.permissionMatches(perm.Name) {
		e.result = true
		return true, nil
	}
	return false, nil
}

func (e *PolicyEvaluator) permissionMatches(permName string) bool {
	if e.requestedPermission == permName {
		return true
	}
	if e.runtime.Action == "" {
		return permName == e.runtime.Resource || strings.HasPrefix(permName, e.runtime.Resource+":")
	}
	return permName == e.requestedPermission
}

// Result returns true if the policy evaluation allowed the request.
func (e *PolicyEvaluator) Result() bool {
	return e.result
}
