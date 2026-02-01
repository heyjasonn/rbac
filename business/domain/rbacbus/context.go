// Package rbacbus: Runtime Context (Flyweight).
// Immutable, shared context for an authorization request; reused across policy evaluation.
package rbacbus

import "github.com/google/uuid"

// RuntimeContext holds the minimal context for an authorization request (Flyweight).
// It is immutable and shared across graph traversal and strategy evaluation.
type RuntimeContext struct {
	// SubjectID is the user or principal being authorized.
	SubjectID uuid.UUID
	// RoleIDs are the roles assigned to the subject for this request.
	RoleIDs []uuid.UUID
	// Resource is the resource being accessed (e.g. "orders", "users").
	Resource string
	// Action is the action requested (e.g. "read", "write", "delete").
	Action string
	// Attributes holds optional key-value context (e.g. resource ID, tenant).
	Attributes map[string]string
}

// NewRuntimeContext returns a new RuntimeContext. Attributes can be nil.
func NewRuntimeContext(subjectID uuid.UUID, roleIDs []uuid.UUID, resource, action string, attributes map[string]string) *RuntimeContext {
	if attributes == nil {
		attributes = make(map[string]string)
	}
	return &RuntimeContext{
		SubjectID:  subjectID,
		RoleIDs:    roleIDs,
		Resource:   resource,
		Action:     action,
		Attributes: attributes,
	}
}

// WithAttribute returns a copy of the context with an additional attribute (immutable).
func (r *RuntimeContext) WithAttribute(key, value string) *RuntimeContext {
	attrs := make(map[string]string, len(r.Attributes)+1)
	for k, v := range r.Attributes {
		attrs[k] = v
	}
	attrs[key] = value
	return &RuntimeContext{
		SubjectID:  r.SubjectID,
		RoleIDs:    r.RoleIDs,
		Resource:   r.Resource,
		Action:     r.Action,
		Attributes: attrs,
	}
}
