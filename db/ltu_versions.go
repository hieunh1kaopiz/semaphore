package db

import "time"

type LtuClientVersion struct {
	ID          int       `db:"id" json:"id"`
	ProjectID   int       `db:"project_id" json:"project_id"`
	InventoryID int       `db:"inventory_id" json:"inventory_id"`
	HostName    string    `db:"host_name" json:"host_name"`
	CurrentTag  *string   `db:"current_tag" json:"current_tag"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

type LtuVersionStore interface {
	GetLatestAvailableVersion(projectID, repoID int) (string, time.Time, error)
	UpsertAvailableVersion(projectID, repoID int, tag string) error
	GetClientVersions(projectID int) ([]LtuClientVersion, error)
	GetClientVersionByHost(projectID int, hostName string) (LtuClientVersion, error)
	UpsertClientVersion(projectID, inventoryID int, hostName, tag string) error
	// LTU custom: host binding
	GetUserAllowedHosts(userID, projectID int) ([]string, error)
}
