package mcp

import (
	"encoding/json"
	"strings"
	"testing"
)

// Strict clients refuse the whole tool list over one schema they cannot read (see inputSchema).
func TestInputSchemasSuitStrictClients(t *testing.T) {
	for name, raw := range map[string]any{
		"list_workspaces": inputSchema[listWorkspacesIn](),
		"update_page":     inputSchema[updatePageIn](),
		"create_page":     inputSchema[createPageIn](),
		"list_projects":   inputSchema[listProjectsIn](),
	} {
		b, err := json.Marshal(raw)
		if err != nil {
			t.Fatal(err)
		}
		s := string(b)
		if !strings.Contains(s, `"properties":{`) || strings.Contains(s, `"null"`) {
			t.Errorf("%s: %s", name, s)
		}
	}
}
