package projects

// LTU custom: per-user host-binding authorization for task triggers.
// Reads target_hosts from task.Environment (survey variable) and checks
// against ltu_user_host_binding for the requesting user.

import (
	"fmt"
	"net/http"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	log "github.com/sirupsen/logrus"
)

// LtuHostAuthorizationMiddleware enforces ltu_user_host_binding rules on task creation.
// Must run after NewTaskMiddleware (needs "task" in context) and after
// GetMustCanMiddleware (only reached by users with CanRunProjectTasks permission).
func LtuHostAuthorizationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := helpers.UserFromContext(r)
		project := helpers.GetFromContext(r, "project").(db.Project)
		task := helpers.GetFromContext(r, "task").(db.Task)
		store := helpers.Store(r)

		// Global site admins bypass all host restrictions
		if user.Admin {
			next.ServeHTTP(w, r)
			return
		}

		ltuStore, ok := store.(db.LtuVersionStore)
		if !ok {
			helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "ltu store not available",
			})
			return
		}

		// Extract target_hosts from task environment (survey variable)
		targetHost := ltuExtractTargetHost(task.Environment)
		if targetHost == "" {
			helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error": "target_hosts is required in environment",
			})
			return
		}

		allowedHosts, err := ltuStore.GetUserAllowedHosts(user.ID, project.ID)
		if err != nil {
			helpers.WriteError(w, err)
			return
		}

		// '*' binding means unrestricted within this project
		for _, h := range allowedHosts {
			if h == "*" {
				next.ServeHTTP(w, r)
				return
			}
		}

		for _, h := range allowedHosts {
			if h == targetHost {
				next.ServeHTTP(w, r)
				return
			}
		}

		log.Infof("[ltu-host-auth] denied: user=%s target=%s project=%d", user.Username, targetHost, project.ID)
		helpers.WriteJSON(w, http.StatusForbidden, map[string]string{
			"error": fmt.Sprintf("user '%s' is not allowed to deploy to host '%s'", user.Username, targetHost),
		})
	})
}
