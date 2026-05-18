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

func (d *SqlDb) GetProjectHostBindings(projectID int) ([]db.LtuHostBindingDetail, error) {
	var rows []db.LtuHostBindingDetail
	_, err := d.selectAll(
		&rows,
		"SELECT b.id, b.user_id, b.project_id, b.allowed_host, b.description, b.created_at,"+
			" u.name, u.username, u.email"+
			" FROM ltu_user_host_binding b"+
			" JOIN `user` u ON b.user_id = u.id"+
			" WHERE b.project_id = ?"+
			" ORDER BY b.user_id ASC, b.allowed_host ASC",
		projectID,
	)
	return rows, err
}

func (d *SqlDb) GetHostBinding(bindingID, projectID int) (db.LtuHostBinding, error) {
	var b db.LtuHostBinding
	err := d.Sql().SelectOne(
		&b,
		d.PrepareQuery("SELECT id, user_id, project_id, allowed_host, description, created_at"+
			" FROM ltu_user_host_binding WHERE id=? AND project_id=?"),
		bindingID, projectID,
	)
	return b, err
}

func (d *SqlDb) GetHostBindingDetail(bindingID, projectID int) (db.LtuHostBindingDetail, error) {
	var b db.LtuHostBindingDetail
	err := d.Sql().SelectOne(
		&b,
		d.PrepareQuery("SELECT b.id, b.user_id, b.project_id, b.allowed_host, b.description, b.created_at,"+
			" u.name, u.username, u.email"+
			" FROM ltu_user_host_binding b"+
			" JOIN `user` u ON b.user_id = u.id"+
			" WHERE b.id=? AND b.project_id=?"),
		bindingID, projectID,
	)
	return b, err
}

func (d *SqlDb) CreateHostBinding(b db.LtuHostBinding) (db.LtuHostBinding, error) {
	count, err := d.Sql().SelectInt(
		d.PrepareQuery("SELECT COUNT(*) FROM ltu_user_host_binding WHERE user_id=? AND project_id=? AND allowed_host=?"),
		b.UserID, b.ProjectID, b.AllowedHost,
	)
	if err != nil {
		return db.LtuHostBinding{}, err
	}
	if count > 0 {
		return db.LtuHostBinding{}, fmt.Errorf("binding already exists: %w", db.ErrInvalidOperation)
	}
	now := tz.Now()
	res, err := d.exec(
		"INSERT INTO ltu_user_host_binding (user_id, project_id, allowed_host, description, created_at, updated_at)"+
			" VALUES (?, ?, ?, ?, ?, ?)",
		b.UserID, b.ProjectID, b.AllowedHost, b.Description, now, now,
	)
	if err != nil {
		return db.LtuHostBinding{}, err
	}
	id, _ := res.LastInsertId()
	b.ID = int(id)
	b.CreatedAt = now
	return b, nil
}

func (d *SqlDb) UpdateHostBinding(b db.LtuHostBinding) error {
	count, err := d.Sql().SelectInt(
		d.PrepareQuery("SELECT COUNT(*) FROM ltu_user_host_binding WHERE user_id=? AND project_id=? AND allowed_host=? AND id!=?"),
		b.UserID, b.ProjectID, b.AllowedHost, b.ID,
	)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("binding already exists: %w", db.ErrInvalidOperation)
	}
	now := tz.Now()
	_, err = d.exec(
		"UPDATE ltu_user_host_binding SET allowed_host=?, description=?, updated_at=? WHERE id=? AND project_id=?",
		b.AllowedHost, b.Description, now, b.ID, b.ProjectID,
	)
	return err
}

func (d *SqlDb) DeleteHostBinding(bindingID, projectID int) error {
	_, err := d.exec(
		"DELETE FROM ltu_user_host_binding WHERE id=? AND project_id=?",
		bindingID, projectID,
	)
	return err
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
