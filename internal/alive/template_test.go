package alive

import (
	"bytes"
	"testing"
)

func TestProbeRequestTemplatesExcludeAgentContext(t *testing.T) {
	templates := map[string][]byte{
		"codex":  codexRequestTemplate,
		"claude": claudeRequestTemplate,
	}
	forbidden := []string{
		"skills_instructions",
		"AGENTS.md",
		"CLAUDE.md",
		"system-reminder",
		"decrypt-hongbao-id",
		"multi_agent",
		"spawn_agent",
		"additional_tools",
		"/home/",
		`"tools"`,
	}
	for name, data := range templates {
		for _, token := range forbidden {
			if bytes.Contains(data, []byte(token)) {
				t.Errorf("%s template contains captured agent context %q", name, token)
			}
		}
	}
}
