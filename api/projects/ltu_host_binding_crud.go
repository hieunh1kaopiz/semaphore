package projects

// LTU custom: admin-only CRUD endpoints for ltu_user_host_binding.
// Endpoints: /api/project/:id/ltu/host-bindings[/:binding_id]
// All endpoints require project owner role (CanManageProjectUsers) or site admin.

import (
	"net/http"
	"os"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
)

// ltuRequireProjectAdmin returns true if the caller is a site admin or project owner.
// Writes 403 and returns false otherwise.
func ltuRequireProjectAdmin(w http.ResponseWriter, r *http.Request) bool {
	me := helpers.GetFromContext(r, "user").(*db.User)
	if me.Admin {
		return true
	}
	perms := helpers.GetFromContext(r, "permissions").(db.ProjectUserPermission)
	if (perms & db.CanManageProjectUsers) == 0 {
		helpers.WriteErrorStatus(w, "admin access required", http.StatusForbidden)
		return false
	}
	return true
}

// ltuValidateAllowedHost returns true if host is "*" or appears as a group name or
// direct host in any static/file inventory of the project.
func ltuValidateAllowedHost(r *http.Request, projectID int, host string) (bool, error) {
	if host == "*" {
		return true, nil
	}
	inventories, err := helpers.Store(r).GetInventories(projectID, db.RetrieveQueryParams{}, nil)
	if err != nil {
		return false, err
	}
	for _, inv := range inventories {
		var content string
		switch inv.Type {
		case db.InventoryStatic:
			content = inv.Inventory
		case db.InventoryFile:
			raw, readErr := os.ReadFile(inv.GetFilename())
			if readErr != nil {
				continue
			}
			content = string(raw)
		default:
			continue
		}
		if ltuHostInContent(content, host) {
			return true, nil
		}
	}
	return false, nil
}

// ltuHostInContent checks whether host appears as a section header or direct
// member host in the parsed INI inventory content.
func ltuHostInContent(content, host string) bool {
	groupMap := ltuParseINIGroups(content)
	for group, members := range groupMap {
		if group == host {
			return true
		}
		for _, m := range members {
			if m == host {
				return true
			}
		}
	}
	return false
}

// ltuGetLtuStore type-asserts the request store to LtuVersionStore or writes 500.
func ltuGetLtuStore(w http.ResponseWriter, r *http.Request) (db.LtuVersionStore, bool) {
	s, ok := helpers.Store(r).(db.LtuVersionStore)
	if !ok {
		helpers.WriteErrorStatus(w, "LTU store not available", http.StatusInternalServerError)
	}
	return s, ok
}

// LtuListHostBindings handles GET /api/project/:id/ltu/host-bindings.
// Response: { "bindings": [{id, user_id, username, email, allowed_host, description, created_at}] }
func LtuListHostBindings(w http.ResponseWriter, r *http.Request) {
	if !ltuRequireProjectAdmin(w, r) {
		return
	}
	project := helpers.GetFromContext(r, "project").(db.Project)
	ltuStore, ok := ltuGetLtuStore(w, r)
	if !ok {
		return
	}
	bindings, err := ltuStore.GetProjectHostBindings(project.ID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}
	helpers.WriteJSON(w, http.StatusOK, map[string]interface{}{"bindings": bindings})
}

// LtuCreateHostBinding handles POST /api/project/:id/ltu/host-bindings.
// Body: { user_id, allowed_host, description }
// Response: { "success": true, "binding": {...} }
func LtuCreateHostBinding(w http.ResponseWriter, r *http.Request) {
	if !ltuRequireProjectAdmin(w, r) {
		return
	}
	project := helpers.GetFromContext(r, "project").(db.Project)

	var body struct {
		UserID      int    `json:"user_id"`
		AllowedHost string `json:"allowed_host"`
		Description string `json:"description"`
	}
	if !helpers.Bind(w, r, &body) {
		return
	}

	if _, err := helpers.Store(r).GetProjectUser(project.ID, body.UserID); err != nil {
		helpers.WriteErrorStatus(w, "user not found in project", http.StatusBadRequest)
		return
	}

	valid, err := ltuValidateAllowedHost(r, project.ID, body.AllowedHost)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}
	if !valid {
		helpers.WriteErrorStatus(w, "allowed_host not found in any project inventory", http.StatusBadRequest)
		return
	}

	ltuStore, ok := ltuGetLtuStore(w, r)
	if !ok {
		return
	}

	created, err := ltuStore.CreateHostBinding(db.LtuHostBinding{
		UserID:      body.UserID,
		ProjectID:   project.ID,
		AllowedHost: body.AllowedHost,
		Description: body.Description,
	})
	if err != nil {
		helpers.WriteError(w, err) // 409 on duplicate
		return
	}

	detail, err := ltuStore.GetHostBindingDetail(created.ID, project.ID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusCreated, map[string]interface{}{"success": true, "binding": detail})
}

// LtuUpdateHostBinding handles PUT /api/project/:id/ltu/host-bindings/:binding_id.
// Body: { allowed_host, description }  (user_id is immutable)
// Response: { "success": true, "binding": {...} }
func LtuUpdateHostBinding(w http.ResponseWriter, r *http.Request) {
	if !ltuRequireProjectAdmin(w, r) {
		return
	}
	project := helpers.GetFromContext(r, "project").(db.Project)

	bindingID, err := strconv.Atoi(mux.Vars(r)["binding_id"])
	if err != nil {
		helpers.WriteErrorStatus(w, "invalid binding ID", http.StatusBadRequest)
		return
	}

	ltuStore, ok := ltuGetLtuStore(w, r)
	if !ok {
		return
	}

	existing, err := ltuStore.GetHostBinding(bindingID, project.ID)
	if err != nil {
		helpers.WriteError(w, err) // 404 if not found
		return
	}

	var body struct {
		AllowedHost string `json:"allowed_host"`
		Description string `json:"description"`
	}
	if !helpers.Bind(w, r, &body) {
		return
	}

	valid, err := ltuValidateAllowedHost(r, project.ID, body.AllowedHost)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}
	if !valid {
		helpers.WriteErrorStatus(w, "allowed_host not found in any project inventory", http.StatusBadRequest)
		return
	}

	existing.AllowedHost = body.AllowedHost
	existing.Description = body.Description

	if err = ltuStore.UpdateHostBinding(existing); err != nil {
		helpers.WriteError(w, err) // 409 on duplicate
		return
	}

	detail, err := ltuStore.GetHostBindingDetail(bindingID, project.ID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, map[string]interface{}{"success": true, "binding": detail})
}

// LtuDeleteHostBinding handles DELETE /api/project/:id/ltu/host-bindings/:binding_id.
// Response: { "success": true }
// Guard: cannot delete your own wildcard binding (prevents admin lockout).
func LtuDeleteHostBinding(w http.ResponseWriter, r *http.Request) {
	if !ltuRequireProjectAdmin(w, r) {
		return
	}
	project := helpers.GetFromContext(r, "project").(db.Project)

	bindingID, err := strconv.Atoi(mux.Vars(r)["binding_id"])
	if err != nil {
		helpers.WriteErrorStatus(w, "invalid binding ID", http.StatusBadRequest)
		return
	}

	ltuStore, ok := ltuGetLtuStore(w, r)
	if !ok {
		return
	}

	binding, err := ltuStore.GetHostBinding(bindingID, project.ID)
	if err != nil {
		helpers.WriteError(w, err) // 404 if not found
		return
	}

	me := helpers.GetFromContext(r, "user").(*db.User)
	if binding.UserID == me.ID && binding.AllowedHost == "*" {
		helpers.WriteErrorStatus(w, "cannot delete your own wildcard binding", http.StatusForbidden)
		return
	}

	if err = ltuStore.DeleteHostBinding(bindingID, project.ID); err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, map[string]interface{}{"success": true})
}
