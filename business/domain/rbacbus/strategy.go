// Package rbacbus: Decision Strategies (Strategy).
// Pluggable strategies for allow/deny decisions during policy evaluation.
package rbacbus

import "github.com/google/uuid"

// Decision is the result of a strategy evaluation.
type Decision int

const (
	DecisionDeny  Decision = 0
	DecisionAllow Decision = 1
)

func (d Decision) Bool() bool { return d == DecisionAllow }

// DecisionStrategy decides allow/deny for a permission in a runtime context.
// Implementations: AllowIfGranted, DenyByDefault, AllowByDefault, etc.
type DecisionStrategy interface {
	Decide(ctx *RuntimeContext, perm Permission, hasDirectGrant bool, roleHasPermission func(roleID uuid.UUID, permName string) bool) Decision
}

// AllowIfGranted denies by default; allows only if the permission is directly granted to at least one of the subject's roles.
type AllowIfGranted struct{}

func (AllowIfGranted) Decide(ctx *RuntimeContext, perm Permission, hasDirectGrant bool, _ func(uuid.UUID, string) bool) Decision {
	if hasDirectGrant {
		return DecisionAllow
	}
	return DecisionDeny
}

// DenyByDefault denies unless explicitly allowed (same as AllowIfGranted when used with direct grants only).
type DenyByDefault struct{}

func (DenyByDefault) Decide(ctx *RuntimeContext, perm Permission, hasDirectGrant bool, roleHasPermission func(uuid.UUID, string) bool) Decision {
	if !hasDirectGrant {
		return DecisionDeny
	}
	return DecisionAllow
}

// AllowByDefault allows unless a deny rule matches (e.g. for permissive environments).
type AllowByDefault struct{}

func (AllowByDefault) Decide(ctx *RuntimeContext, _ Permission, _ bool, _ func(uuid.UUID, string) bool) Decision {
	return DecisionAllow
}

// RoleCheckStrategy allows only if any of the subject's roles has the permission (uses roleHasPermission callback).
type RoleCheckStrategy struct{}

func (RoleCheckStrategy) Decide(ctx *RuntimeContext, perm Permission, hasDirectGrant bool, roleHasPermission func(uuid.UUID, string) bool) Decision {
	for _, roleID := range ctx.RoleIDs {
		if roleHasPermission(roleID, perm.Name) {
			return DecisionAllow
		}
	}
	return DecisionDeny
}
