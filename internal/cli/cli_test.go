package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hanzxtf/hodoo/internal/odoo"
)

func TestResolveIDAmbiguity(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":1,"name":"Acme Web"},{"id":2,"name":"Acme App"}]`))
	}))
	defer srv.Close()

	c, err := odoo.NewClient(odoo.Config{BaseURL: srv.URL, APIKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = ResolveID(context.Background(), c, "project.project", "Acme", nil)
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("expected ambiguity error, got %v", err)
	}
}

func TestResolveIDExactPreferred(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"id":1,"name":"Acme"},{"id":2,"name":"Acme Web"}]`))
	}))
	defer srv.Close()

	c, err := odoo.NewClient(odoo.Config{BaseURL: srv.URL, APIKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	id, err := ResolveID(context.Background(), c, "project.project", "acme", nil)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if id != 1 {
		t.Fatalf("got id %d, want 1", id)
	}
}

func TestDryRunCall(t *testing.T) {
	root := NewRootCmd()
	root.SetArgs([]string{"--dry-run", "call", "project.task", "search_count", "--body", `{"domain":[]}`})
	if err := root.Execute(); err != nil {
		t.Fatalf("dry-run call failed: %v", err)
	}
}

func TestOdooErrorJSON(t *testing.T) {
	oe := &odoo.Error{Kind: odoo.KindOdoo, Status: 500, Message: "Invalid field"}
	b, err := json.Marshal(oe)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"kind":"odoo"`) || !strings.Contains(string(b), `"status":500`) {
		t.Fatalf("unexpected JSON: %s", b)
	}
}
