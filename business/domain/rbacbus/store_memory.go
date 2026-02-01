package rbacbus

import (
	"context"
	"strings"
	"sync"

	"rbac/business/types"

	"github.com/google/uuid"
)

// memStore holds in-memory data for roles, permissions, and bindings.
type memStore struct {
	mu          sync.RWMutex
	roles       map[uuid.UUID]Role
	rolesByName map[string]uuid.UUID
	perms       map[uuid.UUID]Permission
	permsByName map[string]uuid.UUID
	bindings    map[string]struct{} // "roleID:permID"
}

// RoleMemStore implements RoleStore with in-memory storage.
type RoleMemStore struct{ *memStore }

// PermissionMemStore implements PermissionStore with in-memory storage.
type PermissionMemStore struct{ *memStore }

// RolePermissionMemStore implements RolePermissionStore with in-memory storage.
type RolePermissionMemStore struct{ *memStore }

// NewMemoryStores returns RoleStore, PermissionStore, and RolePermissionStore backed by the same in-memory data.
func NewMemoryStores() (RoleStore, PermissionStore, RolePermissionStore) {
	ms := &memStore{
		roles:       make(map[uuid.UUID]Role),
		rolesByName: make(map[string]uuid.UUID),
		perms:       make(map[uuid.UUID]Permission),
		permsByName: make(map[string]uuid.UUID),
		bindings:    make(map[string]struct{}),
	}
	return &RoleMemStore{ms}, &PermissionMemStore{ms}, &RolePermissionMemStore{ms}
}

// RoleStore
func (m *RoleMemStore) Create(ctx context.Context, role Role) error {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	if role.ID == uuid.Nil {
		role.ID = uuid.New()
	}
	if _, exists := m.rolesByName[role.Name]; exists {
		return types.ErrConflict
	}
	m.roles[role.ID] = role
	m.rolesByName[role.Name] = role.ID
	return nil
}

func (m *RoleMemStore) GetByID(ctx context.Context, id uuid.UUID) (*Role, error) {
	_ = ctx
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.roles[id]
	if !ok {
		return nil, types.ErrNotFound
	}
	cp := r
	return &cp, nil
}

func (m *RoleMemStore) GetByName(ctx context.Context, name string) (*Role, error) {
	_ = ctx
	m.mu.RLock()
	defer m.mu.RUnlock()
	id, ok := m.rolesByName[name]
	if !ok {
		return nil, types.ErrNotFound
	}
	r := m.roles[id]
	cp := r
	return &cp, nil
}

func (m *RoleMemStore) List(ctx context.Context) ([]Role, error) {
	_ = ctx
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Role, 0, len(m.roles))
	for _, r := range m.roles {
		out = append(out, r)
	}
	return out, nil
}

func (m *RoleMemStore) Update(ctx context.Context, role Role) error {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.roles[role.ID]; !ok {
		return types.ErrNotFound
	}
	old := m.roles[role.ID]
	if role.Name != old.Name {
		delete(m.rolesByName, old.Name)
		if _, exists := m.rolesByName[role.Name]; exists {
			m.rolesByName[old.Name] = old.ID
			return types.ErrConflict
		}
		m.rolesByName[role.Name] = role.ID
	}
	m.roles[role.ID] = role
	return nil
}

func (m *RoleMemStore) Delete(ctx context.Context, id uuid.UUID) error {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.roles[id]
	if !ok {
		return types.ErrNotFound
	}
	delete(m.roles, id)
	delete(m.rolesByName, r.Name)
	prefix := id.String() + ":"
	for k := range m.bindings {
		if strings.HasPrefix(k, prefix) {
			delete(m.bindings, k)
		}
	}
	return nil
}

// PermissionStore
func (m *PermissionMemStore) Create(ctx context.Context, perm Permission) error {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	if perm.ID == uuid.Nil {
		perm.ID = uuid.New()
	}
	if _, exists := m.permsByName[perm.Name]; exists {
		return types.ErrConflict
	}
	m.perms[perm.ID] = perm
	m.permsByName[perm.Name] = perm.ID
	return nil
}

func (m *PermissionMemStore) GetByID(ctx context.Context, id uuid.UUID) (*Permission, error) {
	_ = ctx
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.perms[id]
	if !ok {
		return nil, types.ErrNotFound
	}
	cp := p
	return &cp, nil
}

func (m *PermissionMemStore) GetByName(ctx context.Context, name string) (*Permission, error) {
	_ = ctx
	m.mu.RLock()
	defer m.mu.RUnlock()
	id, ok := m.permsByName[name]
	if !ok {
		return nil, types.ErrNotFound
	}
	p := m.perms[id]
	cp := p
	return &cp, nil
}

func (m *PermissionMemStore) List(ctx context.Context) ([]Permission, error) {
	_ = ctx
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Permission, 0, len(m.perms))
	for _, p := range m.perms {
		out = append(out, p)
	}
	return out, nil
}

func (m *PermissionMemStore) Delete(ctx context.Context, id uuid.UUID) error {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.perms[id]
	if !ok {
		return types.ErrNotFound
	}
	delete(m.perms, id)
	delete(m.permsByName, p.Name)
	suffix := ":" + id.String()
	for k := range m.bindings {
		if strings.HasSuffix(k, suffix) {
			delete(m.bindings, k)
		}
	}
	return nil
}

// RolePermissionStore
func (m *RolePermissionMemStore) Assign(ctx context.Context, roleID, permissionID uuid.UUID) error {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.roles[roleID]; !ok {
		return types.ErrNotFound
	}
	if _, ok := m.perms[permissionID]; !ok {
		return types.ErrNotFound
	}
	key := roleID.String() + ":" + permissionID.String()
	m.bindings[key] = struct{}{}
	return nil
}

func (m *RolePermissionMemStore) Revoke(ctx context.Context, roleID, permissionID uuid.UUID) error {
	_ = ctx
	m.mu.Lock()
	defer m.mu.Unlock()
	key := roleID.String() + ":" + permissionID.String()
	delete(m.bindings, key)
	return nil
}

func (m *RolePermissionMemStore) ListByRole(ctx context.Context, roleID uuid.UUID) ([]Permission, error) {
	_ = ctx
	m.mu.RLock()
	defer m.mu.RUnlock()
	prefix := roleID.String() + ":"
	var out []Permission
	for k := range m.bindings {
		if !strings.HasPrefix(k, prefix) {
			continue
		}
		parts := strings.SplitN(k, ":", 2)
		if len(parts) != 2 {
			continue
		}
		pid, err := uuid.Parse(parts[1])
		if err != nil {
			continue
		}
		if p, ok := m.perms[pid]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

func (m *RolePermissionMemStore) HasPermission(ctx context.Context, roleID uuid.UUID, permissionName string) (bool, error) {
	_ = ctx
	m.mu.RLock()
	defer m.mu.RUnlock()
	permID, ok := m.permsByName[permissionName]
	if !ok {
		return false, nil
	}
	key := roleID.String() + ":" + permID.String()
	_, ok = m.bindings[key]
	return ok, nil
}

// Ensure interfaces are implemented at compile time.
var (
	_ RoleStore           = (*RoleMemStore)(nil)
	_ PermissionStore     = (*PermissionMemStore)(nil)
	_ RolePermissionStore = (*RolePermissionMemStore)(nil)
)
