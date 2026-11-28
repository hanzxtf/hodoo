package cli

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/hanzxtf/hodoo/internal/odoo"
)

// ResolveID resolves an integer ID or exact/case-insensitive record name on model.
// Fails with an ambiguity error if multiple records match by name.
func ResolveID(ctx context.Context, c *odoo.Client, model, ref string, extraDomain []any) (int64, error) {
	if id, err := strconv.ParseInt(ref, 10, 64); err == nil && id > 0 {
		return id, nil
	}
	domain := append([]any{[]any{"name", "ilike", ref}}, extraDomain...)
	type named struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	matches, err := odoo.SearchRead[named](ctx, c, model, domain, []string{"id", "name"}, 10, 0, "id asc")
	if err != nil {
		return 0, err
	}
	var exact []named
	for _, m := range matches {
		if strings.EqualFold(m.Name, ref) {
			exact = append(exact, m)
		}
	}
	if len(exact) == 1 {
		return exact[0].ID, nil
	}
	if len(exact) > 1 {
		matches = exact
	}
	if len(matches) == 0 {
		return 0, &odoo.Error{Kind: odoo.KindConfig, Message: fmt.Sprintf("%s %q not found", model, ref)}
	}
	if len(matches) == 1 {
		return matches[0].ID, nil
	}
	var names []string
	for _, m := range matches {
		names = append(names, fmt.Sprintf("%d:%q", m.ID, m.Name))
	}
	return 0, &odoo.Error{
		Kind:    odoo.KindConfig,
		Message: fmt.Sprintf("ambiguous %s %q: matches %s", model, ref, strings.Join(names, ", ")),
	}
}

// ResolveUser resolves "me", an integer ID, a login, or a name on res.users.
func ResolveUser(ctx context.Context, c *odoo.Client, ref string) (int64, error) {
	if strings.EqualFold(ref, "me") {
		w, err := c.Whoami(ctx)
		if err != nil {
			return 0, err
		}
		return w.UID, nil
	}
	if id, err := strconv.ParseInt(ref, 10, 64); err == nil && id > 0 {
		return id, nil
	}
	type userRow struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Login string `json:"login"`
	}
	domain := []any{"|", []any{"login", "=ilike", ref}, []any{"name", "ilike", ref}}
	matches, err := odoo.SearchRead[userRow](ctx, c, "res.users", domain, []string{"id", "name", "login"}, 10, 0, "id asc")
	if err != nil {
		return 0, err
	}
	if len(matches) == 0 {
		return 0, &odoo.Error{Kind: odoo.KindConfig, Message: fmt.Sprintf("user %q not found", ref)}
	}
	if len(matches) == 1 {
		return matches[0].ID, nil
	}
	for _, m := range matches {
		if strings.EqualFold(m.Login, ref) || strings.EqualFold(m.Name, ref) {
			return m.ID, nil
		}
	}
	return 0, &odoo.Error{Kind: odoo.KindConfig, Message: fmt.Sprintf("ambiguous user %q", ref)}
}

// ResolveExistingTags resolves existing tags by ID or name (used by ls filters; never creates).
func ResolveExistingTags(ctx context.Context, c *odoo.Client, refs []string) ([]int64, error) {
	ids := make([]int64, 0, len(refs))
	for _, ref := range refs {
		id, err := ResolveID(ctx, c, "project.tags", ref, nil)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// ResolveOrCreateTag resolves a tag by ID or name, creating it if missing (for create/update).
func ResolveOrCreateTag(ctx context.Context, c *odoo.Client, ref string, dryRun bool) (int64, bool, error) {
	if id, err := strconv.ParseInt(ref, 10, 64); err == nil && id > 0 {
		return id, false, nil
	}
	matches, err := odoo.SearchRead[odoo.Tag](ctx, c, "project.tags", []any{[]any{"name", "=ilike", ref}}, []string{"id", "name"}, 2, 0, "id asc")
	if err != nil {
		return 0, false, err
	}
	if len(matches) == 1 {
		return matches[0].ID, false, nil
	}
	if len(matches) > 1 {
		return 0, false, &odoo.Error{Kind: odoo.KindConfig, Message: fmt.Sprintf("ambiguous tag %q", ref)}
	}
	if dryRun {
		return 0, true, nil
	}
	id, err := odoo.Create(ctx, c, "project.tags", map[string]any{"name": ref})
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}
