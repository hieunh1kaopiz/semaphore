package projects

import (
	"bufio"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	log "github.com/sirupsen/logrus"
)

type clientRow struct {
	HostName           string     `json:"host_name"`
	CurrentTag         *string    `json:"current_tag"`
	AvailableTag       *string    `json:"available_tag"`
	UpdateAvailable    bool       `json:"update_available"`
	CurrentUpdatedAt   *time.Time `json:"current_updated_at"`
	AvailableUpdatedAt *time.Time `json:"available_updated_at"`
}

// GetClients handles GET /api/project/:project_id/clients
func GetClients(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)

	ltuStore, ok := helpers.Store(r).(db.LtuVersionStore)
	if !ok {
		helpers.WriteJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "ltu store not available",
		})
		return
	}

	// Case 4: project with no file-type inventory → GetInventories returns empty slice → empty rows below
	inventories, err := helpers.Store(r).GetInventories(project.ID, db.RetrieveQueryParams{}, []db.InventoryType{db.InventoryFile})
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	hosts := make([]string, 0)
	for _, inv := range inventories {
		// inv.Inventory is a file path for InventoryFile type — read from disk
		content, readErr := os.ReadFile(inv.Inventory)
		if readErr != nil {
			// Case 1: file missing — log and skip, don't fail the whole request
			log.WithError(readErr).Warnf("[ltu-clients] inventory file not found: %s", inv.Inventory)
			continue
		}
		hosts = append(hosts, parseAnsibleINIHosts(string(content))...)
	}

	// deduplicate hosts across inventories
	seen := make(map[string]struct{}, len(hosts))
	unique := hosts[:0]
	for _, h := range hosts {
		if _, ok := seen[h]; !ok {
			seen[h] = struct{}{}
			unique = append(unique, h)
		}
	}
	hosts = unique

	// Case 2: host not in ltu_client_versions → current_tag stays nil (zero value of *string)
	clientVersions, err := ltuStore.GetClientVersions(project.ID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}
	cvByHost := make(map[string]db.LtuClientVersion, len(clientVersions))
	for _, cv := range clientVersions {
		cvByHost[cv.HostName] = cv
	}

	// Case 3: no row in ltu_available_versions → availableTag stays nil
	var availableTag *string
	var availableAt *time.Time
	repos, err := helpers.Store(r).GetRepositories(project.ID, db.RetrieveQueryParams{})
	if err != nil {
		helpers.WriteError(w, err)
		return
	}
	for _, repo := range repos {
		tag, fetchedAt, e := ltuStore.GetLatestAvailableVersion(project.ID, repo.ID)
		if e == nil && tag != "" {
			t := tag
			availableTag = &t
			availableAt = &fetchedAt
			break
		}
	}

	rows := make([]clientRow, 0, len(hosts))
	for _, host := range hosts {
		row := clientRow{
			HostName:           host,
			AvailableTag:       availableTag,
			AvailableUpdatedAt: availableAt,
		}
		if cv, ok := cvByHost[host]; ok {
			row.CurrentTag = cv.CurrentTag
			t := cv.UpdatedAt
			row.CurrentUpdatedAt = &t
		}
		// update_available only when both tags are known and differ
		if row.CurrentTag != nil && availableTag != nil {
			row.UpdateAvailable = *row.CurrentTag != *availableTag
		}
		rows = append(rows, row)
	}

	helpers.WriteJSON(w, http.StatusOK, rows)
}

// parseAnsibleINIHosts extracts host names from an Ansible INI inventory string.
// Skips section headers, comments, blank lines, and variable assignment lines.
func parseAnsibleINIHosts(content string) []string {
	var hosts []string
	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || line[0] == '#' || line[0] == ';' || line[0] == '[' {
			continue
		}
		// first token is the host name; skip lines that are pure variable assignments
		host := strings.Fields(line)[0]
		if strings.Contains(host, "=") {
			continue
		}
		hosts = append(hosts, host)
	}
	return hosts
}
