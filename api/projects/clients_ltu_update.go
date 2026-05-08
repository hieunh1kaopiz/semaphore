package projects

import (
	"errors"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
)

type updateClientVersionRequest struct {
	CurrentTag  string `json:"current_tag"`
	InventoryID *int   `json:"inventory_id"`
}

// UpdateClientVersion handles PUT /api/project/:project_id/clients/:host_name/version
func UpdateClientVersion(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)
	hostName := mux.Vars(r)["host_name"]

	ltuStore, ok := helpers.Store(r).(db.LtuVersionStore)
	if !ok {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "ltu store not available",
		})
		return
	}

	var body updateClientVersionRequest
	if !helpers.Bind(w, r, &body) {
		return
	}

	if body.CurrentTag == "" {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "current_tag is required",
		})
		return
	}

	// resolve inventory_id: reuse existing row's value if record already exists
	inventoryID := 0
	existing, err := ltuStore.GetClientVersionByHost(project.ID, hostName)
	if err != nil && !errors.Is(err, db.ErrNotFound) {
		helpers.WriteError(w, err)
		return
	}

	if err == nil {
		// row exists — use its inventory_id
		inventoryID = existing.InventoryID
	} else {
		// new record — inventory_id must be supplied in body
		if body.InventoryID == nil {
			helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error": "inventory_id is required when creating a new client version record",
			})
			return
		}
		inventoryID = *body.InventoryID
	}

	if err := ltuStore.UpsertClientVersion(project.ID, inventoryID, hostName, body.CurrentTag); err != nil {
		helpers.WriteError(w, err)
		return
	}

	updated, err := ltuStore.GetClientVersionByHost(project.ID, hostName)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"client":  updated,
	})
}
