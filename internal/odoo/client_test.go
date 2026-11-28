package odoo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestOdooStringAndMany2One(t *testing.T) {
	raw := `{"name":"T1","description":false,"stage_id":[7,"Inbox"],"project_id":false}`
	var task Task
	if err := json.Unmarshal([]byte(raw), &task); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if task.Description != "" {
		t.Fatalf("expected empty description for false, got %q", task.Description)
	}
	if !task.StageID.Set || task.StageID.ID != 7 || task.StageID.Name != "Inbox" {
		t.Fatalf("unexpected stage_id: %+v", task.StageID)
	}
	if task.ProjectID.Set {
		t.Fatalf("expected unset project_id for false, got %+v", task.ProjectID)
	}
}

func TestParseDeadline(t *testing.T) {
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	got, err := ParseDeadline("+3d", now)
	if err != nil {
		t.Fatalf("ParseDeadline(+3d): %v", err)
	}
	if got != "2026-12-01 10:00:00" {
		t.Fatalf("got %q, want 2026-12-01 10:00:00", got)
	}
	if _, err := ParseDeadline("+3x", now); err == nil {
		t.Fatal("expected error for +3x")
	}
}

func TestClientRetryReadOnce(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte("502 Bad Gateway"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":1,"name":"Acme"}]`))
	}))
	defer srv.Close()

	c, err := NewClient(Config{BaseURL: srv.URL, APIKey: "k", RetryReads: true})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	projects, err := SearchRead[Project](context.Background(), c, "project.project", nil, []string{"id", "name"}, 10, 0, "")
	if err != nil {
		t.Fatalf("SearchRead: %v", err)
	}
	if len(projects) != 1 || projects[0].Name != "Acme" {
		t.Fatalf("unexpected projects: %+v", projects)
	}
	if hits.Load() != 2 {
		t.Fatalf("expected 2 attempts, got %d", hits.Load())
	}
}
