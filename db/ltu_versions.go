package db

import "time"

type LtuHostBinding struct {
	ID          int       `db:"id"           json:"id"`
	UserID      int       `db:"user_id"      json:"user_id"`
	ProjectID   int       `db:"project_id"   json:"project_id"`
	AllowedHost string    `db:"allowed_host" json:"allowed_host"`
	Description string    `db:"description"  json:"description"`
	CreatedAt   time.Time `db:"created_at"   json:"created_at"`
}

type LtuHostBindingDetail struct {
	LtuHostBinding
	Name     string `db:"name"     json:"name"`
	Username string `db:"username" json:"username"`
	Email    string `db:"email"    json:"email"`
}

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
	// LTU custom: host binding read
	GetUserAllowedHosts(userID, projectID int) ([]string, error)
	// LTU custom: host binding CRUD
	GetProjectHostBindings(projectID int) ([]LtuHostBindingDetail, error)
	GetHostBinding(bindingID, projectID int) (LtuHostBinding, error)
	GetHostBindingDetail(bindingID, projectID int) (LtuHostBindingDetail, error)
	CreateHostBinding(b LtuHostBinding) (LtuHostBinding, error)
	UpdateHostBinding(b LtuHostBinding) error
	DeleteHostBinding(bindingID, projectID int) error
}
