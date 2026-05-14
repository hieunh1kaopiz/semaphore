package projects

// LTU custom: helpers for host-binding middleware.

import (
	"encoding/json"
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
			return s
		}
	}
	return ""
}
