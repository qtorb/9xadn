package github

import (
	"encoding/json"
	"strings"
)

// SensDinamics takes out the runs GitHub makes by itself (Dependabot updates,
// Pages: their workflow is under dynamic/, not in the repository). They are not
// the CI of the project, and the detector would propose them as a CI in red.
func SensDinamics(body []byte) []byte {
	var l struct {
		Runs []json.RawMessage `json:"workflow_runs"`
	}
	if json.Unmarshal(body, &l) != nil {
		return body
	}
	keep := []json.RawMessage{}
	for _, r := range l.Runs {
		var x struct {
			Path string `json:"path"`
		}
		if json.Unmarshal(r, &x) == nil && strings.HasPrefix(x.Path, "dynamic/") {
			continue
		}
		keep = append(keep, r)
	}
	out, err := json.Marshal(map[string]any{"workflow_runs": keep})
	if err != nil {
		return body
	}
	return out
}
