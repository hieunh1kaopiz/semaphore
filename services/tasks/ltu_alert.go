package tasks

import (
	"encoding/json"
	"fmt"

	"github.com/semaphoreui/semaphore/db"
)

// ltuExtractTargetHost parses the task Environment JSON and returns the target_hosts value.
func ltuExtractTargetHost(envJSON string) string {
	if envJSON == "" {
		return ""
	}
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(envJSON), &m); err != nil {
		return ""
	}
	if v, ok := m["target_hosts"]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// ltuMailRecipients returns IDs of users who should receive the task completion email.
//   - Human-triggered (UserID != nil): only the triggering user.
//   - Schedule/integration, target_hosts = "ltu_nodes": only admins.
//   - Schedule/integration, specific host: only non-admin users with matching binding.
func (t *TaskRunner) ltuMailRecipients() []int {
	if t.Task.UserID != nil {
		return []int{*t.Task.UserID}
	}

	target := ltuExtractTargetHost(t.Task.Environment)
	if target == "" {
		return nil
	}

	// ltu_nodes is the all-hosts group — notify admins only
	if target == "ltu_nodes" {
		admins, err := t.pool.store.GetAllAdmins()
		if err != nil {
			return nil
		}
		result := make([]int, 0, len(admins))
		for _, a := range admins {
			result = append(result, a.ID)
		}
		return result
	}

	// Specific host — notify non-admin users whose binding matches
	ltuStore, ok := t.pool.store.(db.LtuVersionStore)
	if !ok {
		return nil
	}

	projectUsers, err := t.pool.store.GetProjectUsers(t.Template.ProjectID, db.RetrieveQueryParams{})
	if err != nil {
		return nil
	}

	seen := make(map[int]bool)
	var result []int
	for _, pu := range projectUsers {
		if seen[pu.ID] {
			continue
		}
		user, err := t.pool.store.GetUser(pu.ID)
		if err != nil {
			continue
		}
		if user.Admin {
			continue
		}
		hosts, err := ltuStore.GetUserAllowedHosts(pu.ID, t.Template.ProjectID)
		if err != nil {
			continue
		}
		for _, h := range hosts {
			if h == "*" || h == target {
				result = append(result, pu.ID)
				seen[pu.ID] = true
				break
			}
		}
	}
	return result
}

// ltuMailSubject returns the email subject with task ID, status, and trigger info.
func (t *TaskRunner) ltuMailSubject(author string) string {
	status := t.Task.Status.Format()
	if t.Task.UserID != nil {
		return fmt.Sprintf("[LTU] Task #%d %s — triggered by %s", t.Task.ID, status, author)
	}
	return fmt.Sprintf("[LTU] Task #%d %s — scheduled", t.Task.ID, status)
}
