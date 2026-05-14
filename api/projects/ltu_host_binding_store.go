package projects

// LTU custom: helpers for host-binding middleware — environment parsing and
// Ansible INI group expansion.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/semaphoreui/semaphore/db"
)

// ltuExtractTargetHost parses the task Environment JSON string and returns
// the value of the "target_hosts" survey variable. Returns empty string if
// not present or if the environment cannot be parsed.
func ltuExtractTargetHost(envJSON string) string {
	if envJSON == "" {
		return ""
	}
	var env map[string]interface{}
	if err := json.Unmarshal([]byte(envJSON), &env); err != nil {
		return ""
	}
	if v, ok := env["target_hosts"]; ok {
		if s, ok := v.(string); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

// ltuResolveToHosts resolves a target string (hostname or Ansible group name)
// to individual host names using the task's inventory.
// If target matches a group section in the INI inventory, its members are returned.
// Otherwise [target] is returned unchanged.
// Only static INI inventories are expanded; file-based, YAML, and workspace
// types return [target] as-is.
func ltuResolveToHosts(store db.Store, projectID int, task db.Task, target string) ([]string, error) {
	inv, err := ltuGetInventoryForTask(store, projectID, task)
	if err != nil {
		return nil, fmt.Errorf("load inventory: %w", err)
	}

	var content string
	switch inv.Type {
	case db.InventoryStatic:
		content = inv.Inventory
	case db.InventoryFile:
		raw, readErr := os.ReadFile(inv.GetFilename())
		if readErr != nil {
			return nil, fmt.Errorf("read inventory file: %w", readErr)
		}
		content = string(raw)
	default:
		return []string{target}, nil
	}

	groupMap := ltuParseINIGroups(content)
	if members, isGroup := groupMap[target]; isGroup {
		return members, nil
	}
	return []string{target}, nil
}

// ltuGetInventoryForTask fetches the inventory for a task, preferring the task's
// own InventoryID override over the template's configured inventory.
func ltuGetInventoryForTask(store db.Store, projectID int, task db.Task) (db.Inventory, error) {
	if task.InventoryID != nil {
		return store.GetInventory(projectID, *task.InventoryID)
	}
	tpl, err := store.GetTemplate(projectID, task.TemplateID)
	if err != nil {
		return db.Inventory{}, fmt.Errorf("get template %d: %w", task.TemplateID, err)
	}
	if tpl.InventoryID == nil {
		return db.Inventory{}, fmt.Errorf("template %d has no inventory configured", task.TemplateID)
	}
	return store.GetInventory(projectID, *tpl.InventoryID)
}

// ltuParseINIGroups parses an Ansible INI inventory and returns a map of
// group name → member host names. [group:vars] and [group:children] sections
// are skipped — they contain no direct host entries.
func ltuParseINIGroups(content string) map[string][]string {
	groups := make(map[string][]string)
	currentGroup := ""
	skip := false

	scanner := bufio.NewScanner(strings.NewReader(content))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}
		if line[0] == '[' {
			end := strings.Index(line, "]")
			if end < 0 {
				continue
			}
			header := line[1:end]
			if strings.HasSuffix(header, ":vars") || strings.HasSuffix(header, ":children") {
				skip = true
				currentGroup = ""
			} else {
				skip = false
				currentGroup = header
				if _, exists := groups[currentGroup]; !exists {
					groups[currentGroup] = nil
				}
			}
			continue
		}
		if !skip && currentGroup != "" {
			fields := strings.Fields(line)
			if len(fields) > 0 && !strings.Contains(fields[0], "=") {
				groups[currentGroup] = append(groups[currentGroup], fields[0])
			}
		}
	}
	return groups
}
