package projects

// LTU custom: helpers for filtering schedules by per-user host binding.

import (
	"fmt"
	"net/http"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
)

// ltuScheduleEnv safely returns the environment JSON from a schedule's TaskParams.
func ltuScheduleEnv(s db.Schedule) string {
	if s.TaskParams == nil {
		return ""
	}
	return s.TaskParams.Environment
}

// ltuCanUserAccessSchedule returns true when the schedule's target_hosts is
// covered by the user's allowed_host bindings.
// Pass allowedHosts = []string{"*"} for site admins.
// Literal match only: if the schedule has target_hosts="ltu_nodes", the user
// needs "ltu_nodes" (or "*") in their bindings.
func ltuCanUserAccessSchedule(s db.Schedule, allowedHosts []string) bool {
	for _, h := range allowedHosts {
		if h == "*" {
			return true
		}
	}
	target := ltuExtractTargetHost(ltuScheduleEnv(s))
	if target == "" {
		return false
	}
	for _, h := range allowedHosts {
		if h == target {
			return true
		}
	}
	return false
}

// ltuFilterSchedules returns the subset of schedules the user may see.
func ltuFilterSchedules(schedules []db.ScheduleWithTpl, allowedHosts []string) []db.ScheduleWithTpl {
	out := make([]db.ScheduleWithTpl, 0, len(schedules))
	for _, s := range schedules {
		if ltuCanUserAccessSchedule(s.Schedule, allowedHosts) {
			out = append(out, s)
		}
	}
	return out
}

// ltuGetAllowedHosts returns the current user's allowed hosts.
// Site admins get []string{"*"} without a DB round-trip.
func ltuGetAllowedHosts(r *http.Request) ([]string, error) {
	user := helpers.UserFromContext(r)
	if user.Admin {
		return []string{"*"}, nil
	}
	project := helpers.GetFromContext(r, "project").(db.Project)
	ltuStore, ok := helpers.Store(r).(db.LtuVersionStore)
	if !ok {
		return nil, fmt.Errorf("ltu store not available")
	}
	return ltuStore.GetUserAllowedHosts(user.ID, project.ID)
}

// ltuFilterProjectSchedules is a convenience wrapper for list endpoints.
// Returns an empty slice on store error (safe default).
func ltuFilterProjectSchedules(r *http.Request, schedules []db.ScheduleWithTpl) []db.ScheduleWithTpl {
	allowedHosts, err := ltuGetAllowedHosts(r)
	if err != nil {
		return []db.ScheduleWithTpl{}
	}
	return ltuFilterSchedules(schedules, allowedHosts)
}

// ltuCheckScheduleAccess checks whether the current user may access schedule s.
// On denial it writes the HTTP error and returns false.
// Use http.StatusNotFound for GET-one (don't leak existence),
// http.StatusForbidden for mutations.
func ltuCheckScheduleAccess(r *http.Request, s db.Schedule, w http.ResponseWriter, statusOnDeny int) bool {
	allowedHosts, err := ltuGetAllowedHosts(r)
	if err != nil {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "ltu store not available",
		})
		return false
	}
	if ltuCanUserAccessSchedule(s, allowedHosts) {
		return true
	}
	var msg string
	if statusOnDeny == http.StatusNotFound {
		msg = "not found"
	} else {
		user := helpers.UserFromContext(r)
		target := ltuExtractTargetHost(ltuScheduleEnv(s))
		msg = fmt.Sprintf("user '%s' is not allowed to manage schedule for host '%s'", user.Username, target)
	}
	helpers.WriteJSON(w, statusOnDeny, map[string]string{"error": msg})
	return false
}
