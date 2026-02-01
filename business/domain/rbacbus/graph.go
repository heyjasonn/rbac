// Package rbacbus: Permission Graph (Composite).
// Hierarchical graph of permissions; nodes can have children for composite structure.
package rbacbus

import "github.com/google/uuid"

// PermissionNode is the Composite component: a node in the permission graph.
// It can represent a single permission (leaf) or a group with children.
type PermissionNode interface {
	// Permission returns the permission at this node.
	Permission() Permission
	// Children returns child nodes (empty for leaves).
	Children() []PermissionNode
	// AddChild adds a child node (for composite building).
	AddChild(node PermissionNode)
	// Accept runs the visitor on this node and recursively on children.
	Accept(v GraphVisitor) (stop bool, err error)
}

// permissionNode is the concrete composite/leaf node.
type permissionNode struct {
	perm     Permission
	children []PermissionNode
}

// NewPermissionNode creates a node for the given permission.
func NewPermissionNode(perm Permission) PermissionNode {
	return &permissionNode{
		perm:     perm,
		children: make([]PermissionNode, 0),
	}
}

func (n *permissionNode) Permission() Permission       { return n.perm }
func (n *permissionNode) Children() []PermissionNode  { return n.children }

func (n *permissionNode) AddChild(node PermissionNode) {
	n.children = append(n.children, node)
}

func (n *permissionNode) Accept(v GraphVisitor) (stop bool, err error) {
	stop, err = v.VisitNode(n)
	if err != nil || stop {
		return stop, err
	}
	for _, child := range n.children {
		stop, err = child.Accept(v)
		if err != nil || stop {
			return stop, err
		}
	}
	return false, nil
}

// PermissionGraph holds the root nodes of the composite tree.
type PermissionGraph struct {
	roots []PermissionNode
}

// NewPermissionGraph creates an empty graph.
func NewPermissionGraph() *PermissionGraph {
	return &PermissionGraph{roots: make([]PermissionNode, 0)}
}

// AddRoot adds a root node.
func (g *PermissionGraph) AddRoot(node PermissionNode) {
	g.roots = append(g.roots, node)
}

// Roots returns the root nodes.
func (g *PermissionGraph) Roots() []PermissionNode {
	return g.roots
}

// Accept runs the visitor on all roots (depth-first).
func (g *PermissionGraph) Accept(v GraphVisitor) error {
	for _, root := range g.roots {
		stop, err := root.Accept(v)
		if err != nil {
			return err
		}
		if stop {
			break
		}
	}
	return nil
}

// GraphVisitor is the Visitor for the permission graph (used by Policy Evaluation).
type GraphVisitor interface {
	VisitNode(node PermissionNode) (stop bool, err error)
}

// BuildGraphFromPermissions builds a PermissionGraph from a flat list of permissions using ParentID.
// Permissions with nil ParentID become roots; others are attached under their parent.
func BuildGraphFromPermissions(permissions []Permission) *PermissionGraph {
	g := NewPermissionGraph()
	if len(permissions) == 0 {
		return g
	}
	byID := make(map[uuid.UUID]PermissionNode)
	for _, p := range permissions {
		byID[p.ID] = NewPermissionNode(p)
	}
	for _, p := range permissions {
		node := byID[p.ID]
		if p.ParentID == nil {
			g.AddRoot(node)
			continue
		}
		parent, ok := byID[*p.ParentID]
		if ok {
			parent.AddChild(node)
		} else {
			g.AddRoot(node)
		}
	}
	return g
}
