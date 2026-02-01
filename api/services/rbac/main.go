// Package main runs the RBAC HTTP service.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rbac/app/domain/rbacapp"
	"rbac/business/domain/rbacbus"
	"rbac/business/types"
	"rbac/configs"
	"rbac/foundation/logger"
	"rbac/foundation/web"

	"github.com/google/uuid"
)

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	cfg, err := configs.Load()
	if err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return err
	}

	log := logger.New(nil)

	// Business and app layers
	roleStore, permStore, rolePermStore := rbacbus.NewMemoryStores()
	core := &rbacapp.Core{
		Roles:           roleStore,
		Permissions:     permStore,
		RolePermissions: rolePermStore,
	}

	// Web app
	app := web.New(web.Config{
		Host:         cfg.Server.Host,
		Port:         cfg.Server.Port,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}, log)

	// Routes
	app.HandleFunc("/v1/liveness", handleLiveness)
	app.HandleFunc("/v1/readiness", handleReadiness)
	app.HandleFunc("/v1/roles", handleRoles(core))
	app.HandleFunc("/v1/permissions", handlePermissions(core))
	app.HandleFunc("/v1/authorize", handleAuthorize(core))

	// Graceful shutdown
	serverCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := app.Start(); err != nil && err != http.ErrServerClosed {
			log.Error("server error", "error", err)
		}
	}()

	<-serverCtx.Done()
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown error", "error", err)
		return err
	}
	return nil
}

func handleLiveness(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func handleReadiness(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ready"}`))
}

func handleRoles(core *rbacapp.Core) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			listRoles(w, r, core)
		case http.MethodPost:
			createRole(w, r, core)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	}
}

func listRoles(w http.ResponseWriter, r *http.Request, core *rbacapp.Core) {
	roles, err := core.ListRoles(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"roles": roles})
}

func createRole(w http.ResponseWriter, r *http.Request, core *rbacapp.Core) {
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	role, err := core.CreateRole(r.Context(), rbacapp.CreateRoleInput{
		Name:        body.Name,
		Description: body.Description,
	})
	if err != nil {
		if errors.Is(err, types.ErrConflict) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(role)
}

func handlePermissions(core *rbacapp.Core) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			listPermissions(w, r, core)
		case http.MethodPost:
			createPermission(w, r, core)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	}
}

func listPermissions(w http.ResponseWriter, r *http.Request, core *rbacapp.Core) {
	perms, err := core.ListPermissions(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"permissions": perms})
}

func createPermission(w http.ResponseWriter, r *http.Request, core *rbacapp.Core) {
	var body struct {
		Name     string  `json:"name"`
		ParentID *string `json:"parent_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}
	var parentID *uuid.UUID
	if body.ParentID != nil && *body.ParentID != "" {
		id, err := uuid.Parse(*body.ParentID)
		if err != nil {
			http.Error(w, "invalid parent_id", http.StatusBadRequest)
			return
		}
		parentID = &id
	}
	perm, err := core.CreatePermission(r.Context(), rbacapp.CreatePermissionInput{Name: body.Name, ParentID: parentID})
	if err != nil {
		if errors.Is(err, types.ErrConflict) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(perm)
}

func handleAuthorize(core *rbacapp.Core) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			SubjectID  string            `json:"subject_id"`
			RoleIDs    []string          `json:"role_ids"`
			Resource   string            `json:"resource"`
			Action     string            `json:"action"`
			Attributes map[string]string `json:"attributes"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		subjectID, err := uuid.Parse(body.SubjectID)
		if err != nil {
			http.Error(w, "invalid subject_id", http.StatusBadRequest)
			return
		}
		roleIDs := make([]uuid.UUID, 0, len(body.RoleIDs))
		for _, s := range body.RoleIDs {
			id, err := uuid.Parse(s)
			if err != nil {
				http.Error(w, "invalid role_id", http.StatusBadRequest)
				return
			}
			roleIDs = append(roleIDs, id)
		}
		allowed, err := core.Authorize(r.Context(), rbacapp.AuthzRequest{
			SubjectID:  subjectID,
			RoleIDs:    roleIDs,
			Resource:   body.Resource,
			Action:     body.Action,
			Attributes: body.Attributes,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]bool{"allowed": allowed})
	}
}
