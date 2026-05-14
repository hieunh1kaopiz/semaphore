package projects

// LTU custom: task history visibility rules.
//
// A non-admin user can see a task when:
//   (a) they triggered it (task.user_id == user.id), OR
//   (b) the task was triggered by a schedule/integration (user_id IS NULL)
//       AND the task's target_hosts is in their ltu_user_host_binding list.
//
// '*' binding grants visibility of all tasks in the project.

import (
	"net/http"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
)

// ltuCanViewTask returns true when a user with the given id and allowedHosts
// may see this task.
func ltuCanViewTask(task db.Task, userID int, allowedHosts []string) bool {
	for _, h := range allowedHosts {
		if h == "*" {
			return true
		}
	}
	// own task
	if task.UserID != nil && *task.UserID == userID {
		return true
	}
	// null-owner task (schedule / integration): check target_hosts
	if task.UserID == nil {
		target := ltuExtractTargetHost(task.Environment)
		if target == "" {
			return false
		}
		for _, h := range allowedHosts {
			if h == target {
				return true
			}
		}
	}
	return false
}

// ltuFilterTasks returns the subset of tasks the user may see.
func ltuFilterTasks(tasks []db.TaskWithTpl, userID int, allowedHosts []string) []db.TaskWithTpl {
	out := make([]db.TaskWithTpl, 0, len(tasks))
	for _, t := range tasks {
		if ltuCanViewTask(t.Task, userID, allowedHosts) {
			out = append(out, t)
		}
	}
	return out
}

// ltuCheckTaskOwnership returns true when the current user may view the task.
// Writes 404 and returns false when access is denied.
func ltuCheckTaskOwnership(r *http.Request, task db.Task, w http.ResponseWriter) bool {
	user := helpers.UserFromContext(r)
	if user.Admin {
		return true
	}
	allowedHosts, err := ltuGetAllowedHosts(r)
	if err != nil {
		allowedHosts = []string{}
	}
	if ltuCanViewTask(task, user.ID, allowedHosts) {
		return true
	}
	helpers.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
	return false
}
