package projects

// LTU custom: task history filtering — each user only sees tasks they triggered.

import (
	"net/http"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
)

// ltuTaskUserFilter returns nil for site admins (no filter applied) or a
// TaskFilter that restricts results to tasks triggered by the current user.
func ltuTaskUserFilter(r *http.Request) *db.TaskFilter {
	user := helpers.UserFromContext(r)
	if user.Admin {
		return nil
	}
	return &db.TaskFilter{UserID: &user.ID}
}

// ltuCheckTaskOwnership returns true when the current user may view the task.
// Non-admin users may only view tasks they personally triggered.
// Writes 404 (not 403) and returns false when access is denied.
func ltuCheckTaskOwnership(r *http.Request, task db.Task, w http.ResponseWriter) bool {
	user := helpers.UserFromContext(r)
	if user.Admin {
		return true
	}
	if task.UserID == nil || *task.UserID != user.ID {
		helpers.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return false
	}
	return true
}
