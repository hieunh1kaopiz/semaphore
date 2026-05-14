package projects

// LTU custom: schedule CRUD for task_runner-level users.
// Endpoints: /api/project/:id/ltu/schedules[/:sid]
// Requires only CanRunProjectTasks; enforces ltu_user_host_binding filtering.

import (
	"fmt"
	"net/http"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
)

// LtuGetSchedules lists schedules visible to the current user based on their host bindings.
func LtuGetSchedules(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)

	tplSchedules, err := helpers.Store(r).GetProjectSchedules(project.ID, true, false)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, ltuFilterProjectSchedules(r, tplSchedules))
}

// LtuGetSchedule returns a single schedule if the user is allowed to see it.
// Returns 404 (not 403) to avoid leaking schedule existence.
func LtuGetSchedule(w http.ResponseWriter, r *http.Request) {
	schedule := helpers.GetFromContext(r, "schedule").(db.Schedule)
	if !ltuCheckScheduleAccess(r, schedule, w, http.StatusNotFound) {
		return
	}
	helpers.WriteJSON(w, http.StatusOK, schedule)
}

// LtuAddSchedule creates a schedule, restricted to the user's allowed hosts.
func LtuAddSchedule(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)

	var schedule db.Schedule
	if !helpers.Bind(w, r, &schedule) {
		return
	}

	if !ltuCheckScheduleAccess(r, schedule, w, http.StatusForbidden) {
		return
	}

	if !validateSchedulePayload(&schedule, w) {
		return
	}

	schedule.ProjectID = project.ID
	schedule, err := helpers.Store(r).CreateSchedule(schedule)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.EventLog(r, helpers.EventLogCreate, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   project.ID,
		ObjectType:  db.EventSchedule,
		ObjectID:    schedule.ID,
		Description: fmt.Sprintf("Schedule ID %d created", schedule.ID),
	})

	refreshSchedulePool(r)
	helpers.WriteJSON(w, http.StatusCreated, schedule)
}

// LtuUpdateSchedule updates a schedule the user is allowed to manage.
func LtuUpdateSchedule(w http.ResponseWriter, r *http.Request) {
	oldSchedule := helpers.GetFromContext(r, "schedule").(db.Schedule)

	var schedule db.Schedule
	if !helpers.Bind(w, r, &schedule) {
		return
	}

	if !ltuCheckScheduleAccess(r, oldSchedule, w, http.StatusForbidden) {
		return
	}
	if !ltuCheckScheduleAccess(r, schedule, w, http.StatusForbidden) {
		return
	}

	if schedule.ID != oldSchedule.ID {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "schedule id in URL and in body must be the same",
		})
		return
	}

	if schedule.ProjectID != oldSchedule.ProjectID {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "You can not move schedule to other project",
		})
		return
	}

	if !validateSchedulePayload(&schedule, w) {
		return
	}

	err := helpers.Store(r).UpdateSchedule(schedule)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.EventLog(r, helpers.EventLogUpdate, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   oldSchedule.ProjectID,
		ObjectType:  db.EventSchedule,
		ObjectID:    oldSchedule.ID,
		Description: fmt.Sprintf("Schedule ID %d updated", schedule.ID),
	})

	refreshSchedulePool(r)
	w.WriteHeader(http.StatusNoContent)
}

// LtuSetScheduleActive enables or disables a schedule the user is allowed to manage.
func LtuSetScheduleActive(w http.ResponseWriter, r *http.Request) {
	oldSchedule := helpers.GetFromContext(r, "schedule").(db.Schedule)

	if !ltuCheckScheduleAccess(r, oldSchedule, w, http.StatusForbidden) {
		return
	}

	var req struct {
		Active bool `json:"active"`
	}
	if !helpers.Bind(w, r, &req) {
		return
	}

	err := helpers.Store(r).SetScheduleActive(oldSchedule.ProjectID, oldSchedule.ID, req.Active)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.EventLog(r, helpers.EventLogUpdate, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   oldSchedule.ProjectID,
		ObjectType:  db.EventSchedule,
		ObjectID:    oldSchedule.ID,
		Description: fmt.Sprintf("Schedule ID %d updated", oldSchedule.ID),
	})

	refreshSchedulePool(r)
	w.WriteHeader(http.StatusNoContent)
}

// LtuRemoveSchedule deletes a schedule the user is allowed to manage.
func LtuRemoveSchedule(w http.ResponseWriter, r *http.Request) {
	schedule := helpers.GetFromContext(r, "schedule").(db.Schedule)

	if !ltuCheckScheduleAccess(r, schedule, w, http.StatusForbidden) {
		return
	}

	err := helpers.Store(r).DeleteSchedule(schedule.ProjectID, schedule.ID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.EventLog(r, helpers.EventLogDelete, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   schedule.ProjectID,
		ObjectType:  db.EventSchedule,
		ObjectID:    schedule.ID,
		Description: fmt.Sprintf("Schedule ID %d deleted", schedule.ID),
	})

	refreshSchedulePool(r)
	w.WriteHeader(http.StatusNoContent)
}
