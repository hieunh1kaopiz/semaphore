package sql

import (
	"fmt"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/tz"
	"github.com/semaphoreui/semaphore/util"
)

func (d *SqlDb) GetLatestAvailableVersion(projectID, repoID int) (string, time.Time, error) {
	type row struct {
		LatestTag string    `db:"latest_tag"`
		FetchedAt time.Time `db:"fetched_at"`
	}

	var r row
	err := d.Sql().SelectOne(
		&r,
		d.PrepareQuery("select latest_tag, fetched_at from ltu_available_versions where project_id=? and repository_id=?"),
		projectID, repoID,
	)
	if err != nil {
		return "", time.Time{}, err
	}
	return r.LatestTag, r.FetchedAt, nil
}

func (d *SqlDb) UpsertAvailableVersion(projectID, repoID int, tag string) error {
	now := tz.Now()

	var query string
	switch d.GetDialect() {
	case util.DbDriverMySQL:
		query = "insert into ltu_available_versions (project_id, repository_id, latest_tag, fetched_at)" +
			" values (?, ?, ?, ?)" +
			" on duplicate key update latest_tag = values(latest_tag), fetched_at = values(fetched_at)"
	case util.DbDriverPostgres:
		query = "insert into ltu_available_versions (project_id, repository_id, latest_tag, fetched_at)" +
			" values ($1, $2, $3, $4)" +
			" on conflict (project_id, repository_id) do update set latest_tag = excluded.latest_tag, fetched_at = excluded.fetched_at"
	default: // sqlite
		query = "insert or replace into ltu_available_versions (project_id, repository_id, latest_tag, fetched_at)" +
			" values (?, ?, ?, ?)"
	}

	_, err := d.exec(query, projectID, repoID, tag, now)
	return err
}

func (d *SqlDb) GetClientVersions(projectID int) ([]db.LtuClientVersion, error) {
	var versions []db.LtuClientVersion
	_, err := d.selectAll(
		&versions,
		"select id, project_id, inventory_id, host_name, current_tag, updated_at"+
			" from ltu_client_versions where project_id=? order by host_name asc",
		projectID,
	)
	if err != nil {
		return nil, err
	}
	return versions, nil
}

func (d *SqlDb) GetClientVersionByHost(projectID int, hostName string) (db.LtuClientVersion, error) {
	var v db.LtuClientVersion
	err := d.Sql().SelectOne(
		&v,
		d.PrepareQuery("select id, project_id, inventory_id, host_name, current_tag, updated_at"+
			" from ltu_client_versions where project_id=? and host_name=?"),
		projectID, hostName,
	)
	return v, err
}

func (d *SqlDb) UpsertClientVersion(projectID, inventoryID int, hostName, tag string) error {
	now := tz.Now()

	var query string
	switch d.GetDialect() {
	case util.DbDriverMySQL:
		query = "insert into ltu_client_versions (project_id, inventory_id, host_name, current_tag, updated_at)" +
			" values (?, ?, ?, ?, ?)" +
			" on duplicate key update current_tag = values(current_tag), updated_at = values(updated_at)"
	case util.DbDriverPostgres:
		query = "insert into ltu_client_versions (project_id, inventory_id, host_name, current_tag, updated_at)" +
			" values ($1, $2, $3, $4, $5)" +
			" on conflict (project_id, inventory_id, host_name) do update set current_tag = excluded.current_tag, updated_at = excluded.updated_at"
	default: // sqlite
		query = "insert or replace into ltu_client_versions (project_id, inventory_id, host_name, current_tag, updated_at)" +
			" values (?, ?, ?, ?, ?)"
	}

	_, err := d.exec(query, projectID, inventoryID, hostName, tag, now)
	if err != nil {
		return fmt.Errorf("upsert client version %s: %w", hostName, err)
	}
	return nil
}

// LTU custom: GetUserAllowedHosts returns the allowed_host values for a user in a project.
func (d *SqlDb) GetUserAllowedHosts(userID, projectID int) ([]string, error) {
	type row struct {
		AllowedHost string `db:"allowed_host"`
	}
	var rows []row
	_, err := d.selectAll(
		&rows,
		"select allowed_host from ltu_user_host_binding where user_id=? and project_id=?",
		userID, projectID,
	)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.AllowedHost
	}
	return out, nil
}
