package agentcontext_test

import (
	"strings"
	"testing"

	"webtyp.com/agentcontext"
	"webtyp.com/llm"
)

type lenQuarterCounter struct{}

func (lenQuarterCounter) CountTokens(s string) int { return (len(s) + 3) / 4 }

func TestCompile_SessionAndScreenContext(t *testing.T) {
	in := agentcontext.Input{
		Identity: agentcontext.Identity{Name: "Asistente", Role: "Ayudante de pantalla"},
		Session: agentcontext.SessionContext{
			AppName:    "Acme Clinic",
			UserName:   "Ana",
			LocalModel: true,
		},
		Screen: agentcontext.ScreenContext{
			ID:     "service_catalog.specialties",
			Module: "service_catalog",
			Label:  "Especialidades",
			Help:   "Administra las especialidades médicas.",
		},
		Turns: []agentcontext.Turn{
			{ID: "u1", Message: llm.Message{Role: llm.RoleUser, Content: "Cambia el color de Pediatría a verde"}, CreatedAt: 1790686800},
		},
		UTCOffsetMinutes: -180,
	}

	req, err := agentcontext.Compile(in, agentcontext.Budget{ContextTokens: 4096, OutputTokens: 256}, lenQuarterCounter{})
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	for _, want := range []string{
		"App: Acme Clinic",
		"User: Ana",
		"Screen: Especialidades (service_catalog)",
		"Screen help: Administra las especialidades médicas.",
	} {
		if !strings.Contains(req.System, want) {
			t.Errorf("system prompt missing %q:\n%s", want, req.System)
		}
	}
}

func TestCompile_RemoteModelOmitsUserName(t *testing.T) {
	in := agentcontext.Input{
		Identity: agentcontext.Identity{Name: "Asistente"},
		Session: agentcontext.SessionContext{
			AppName:    "Acme Clinic",
			UserName:   "Ana",
			LocalModel: false,
		},
	}

	req, err := agentcontext.Compile(in, agentcontext.Budget{ContextTokens: 4096, OutputTokens: 256}, lenQuarterCounter{})
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if strings.Contains(req.System, "Ana") {
		t.Fatalf("remote model must not receive UserName, got:\n%s", req.System)
	}
	if !strings.Contains(req.System, "App: Acme Clinic") {
		t.Fatalf("expected AppName in system prompt, got:\n%s", req.System)
	}
}
