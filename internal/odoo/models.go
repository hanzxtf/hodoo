package odoo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

// VersionInfo is returned by GET /web/version.
type VersionInfo struct {
	Version     string `json:"version"`
	VersionInfo []any  `json:"version_info"`
}

// WhoamiInfo combines res.users/context_get, res.users/read, and /web/version.
type WhoamiInfo struct {
	UID     int64      `json:"uid"`
	Name    string     `json:"name,omitempty"`
	Login   string     `json:"login,omitempty"`
	Email   OdooString `json:"email,omitempty"`
	Lang    string     `json:"lang,omitempty"`
	TZ      string     `json:"tz,omitempty"`
	URL     string     `json:"url,omitempty"`
	Version string     `json:"version,omitempty"`
}

// Project maps to Odoo's project.project model.
type Project struct {
	ID                int64      `json:"id"`
	Name              string     `json:"name"`
	Active            bool       `json:"active"`
	StageID           Many2One   `json:"stage_id"`
	UserID            Many2One   `json:"user_id"`
	PartnerID         Many2One   `json:"partner_id"`
	PrivacyVisibility OdooString `json:"privacy_visibility"`
	TagIDs            []int64    `json:"tag_ids"`
	TypeIDs           []int64    `json:"type_ids"`
	TaskCount         int        `json:"task_count"`
	AllowMilestones   bool       `json:"allow_milestones"`
	AllowTaskDeps     bool       `json:"allow_task_dependencies"`
	DateStart         OdooString `json:"date_start"`
	Date              OdooString `json:"date"`
	Description       OdooString `json:"description"`
	MessageIDs        []int64    `json:"message_ids,omitempty"`
}

// Task maps to Odoo's project.task model.
type Task struct {
	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	Active         bool       `json:"active"`
	ProjectID      Many2One   `json:"project_id"`
	StageID        Many2One   `json:"stage_id"`
	ParentID       Many2One   `json:"parent_id"`
	PartnerID      Many2One   `json:"partner_id"`
	UserIDs        []int64    `json:"user_ids"`
	TagIDs         []int64    `json:"tag_ids"`
	MilestoneID    Many2One   `json:"milestone_id"`
	State          OdooString `json:"state"`
	Priority       OdooString `json:"priority"`
	DateDeadline   OdooString `json:"date_deadline"`
	AllocatedHours float64    `json:"allocated_hours"`
	Description    OdooString `json:"description"`
	DependOnIDs    []int64    `json:"depend_on_ids"`
	DependentIDs   []int64    `json:"dependent_ids"`
	MessageIDs     []int64    `json:"message_ids,omitempty"`
}

// TaskStage maps to Odoo's project.task.type model (kanban columns).
type TaskStage struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Sequence   int     `json:"sequence"`
	Fold       bool    `json:"fold"`
	ProjectIDs []int64 `json:"project_ids"`
}

// ProjectStage maps to Odoo's project.project.stage model.
type ProjectStage struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Sequence int    `json:"sequence"`
	Fold     bool   `json:"fold"`
}

// Tag maps to Odoo's project.tags model (shared by projects and tasks).
type Tag struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color int    `json:"color"`
}

// Milestone maps to Odoo's project.milestone model.
type Milestone struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	ProjectID Many2One   `json:"project_id"`
	Deadline  OdooString `json:"deadline"`
	IsReached bool       `json:"is_reached"`
}

// ChatterMessage maps to Odoo's mail.message model.
type ChatterMessage struct {
	ID          int64      `json:"id"`
	Date        OdooString `json:"date"`
	AuthorID    Many2One   `json:"author_id"`
	Body        OdooString `json:"body"`
	MessageType OdooString `json:"message_type"`
	SubtypeID   Many2One   `json:"subtype_id"`
}

// StateToOdoo maps CLI state names to Odoo project.task state values.
var StateToOdoo = map[string]string{
	"in-progress":          "01_in_progress",
	"changes-requested":    "02_changes_requested",
	"approved":             "03_approved",
	"done":                 "1_done",
	"canceled":             "1_canceled",
	"waiting":              "04_waiting_normal",
	"01_in_progress":       "01_in_progress",
	"02_changes_requested": "02_changes_requested",
	"03_approved":          "03_approved",
	"1_done":               "1_done",
	"1_canceled":           "1_canceled",
	"04_waiting_normal":    "04_waiting_normal",
}

// PriorityToOdoo maps CLI priority names to Odoo project.task priority values.
var PriorityToOdoo = map[string]string{
	"low":    "0",
	"medium": "1",
	"high":   "2",
	"urgent": "3",
	"0":      "0",
	"1":      "1",
	"2":      "2",
	"3":      "3",
}

// VisibilityToOdoo maps CLI visibility names to Odoo project.project privacy_visibility values.
var VisibilityToOdoo = map[string]string{
	"followers":     "followers",
	"invited-users": "invited_users",
	"invited_users": "invited_users",
	"employees":     "employees",
	"portal":        "portal",
}

// SearchRead runs <model>/search_read with explicit fields, domain, limit, offset, and order.
func SearchRead[T any](ctx context.Context, c *Client, model string, domain []any, fields []string, limit, offset int, order string) ([]T, error) {
	if domain == nil {
		domain = []any{}
	}
	body := map[string]any{
		"domain": domain,
		"fields": fields,
	}
	if limit > 0 {
		body["limit"] = limit
	}
	if offset > 0 {
		body["offset"] = offset
	}
	if order != "" {
		body["order"] = order
	}
	var out []T
	if err := c.Call(ctx, model, "search_read", body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SearchCount runs <model>/search_count.
func SearchCount(ctx context.Context, c *Client, model string, domain []any) (int, error) {
	if domain == nil {
		domain = []any{}
	}
	var count int
	if err := c.Call(ctx, model, "search_count", map[string]any{"domain": domain}, &count); err != nil {
		return 0, err
	}
	return count, nil
}

// Create runs <model>/create with vals_list and returns the created record ID.
func Create(ctx context.Context, c *Client, model string, vals map[string]any) (int64, error) {
	var ids []int64
	body := map[string]any{"vals_list": []map[string]any{vals}}
	if err := c.Call(ctx, model, "create", body, &ids); err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, &Error{Kind: KindDecode, Message: "create returned empty id list"}
	}
	return ids[0], nil
}

// Write runs <model>/write on ids with vals.
func Write(ctx context.Context, c *Client, model string, ids []int64, vals map[string]any) error {
	body := map[string]any{
		"ids":  ids,
		"vals": vals,
	}
	return c.Call(ctx, model, "write", body, nil)
}

// Unlink runs <model>/unlink on ids.
func Unlink(ctx context.Context, c *Client, model string, ids []int64) error {
	body := map[string]any{"ids": ids}
	return c.Call(ctx, model, "unlink", body, nil)
}

// DecodeSingleID decodes an Odoo JSON-2 response that may be either an int64 or [int64].
func DecodeSingleID(raw json.RawMessage) (int64, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) > 0 && raw[0] == '[' {
		var ids []int64
		if err := json.Unmarshal(raw, &ids); err != nil {
			return 0, err
		}
		if len(ids) == 0 {
			return 0, &Error{Kind: KindDecode, Message: "expected non-empty id list"}
		}
		return ids[0], nil
	}
	var id int64
	if err := json.Unmarshal(raw, &id); err != nil {
		return 0, err
	}
	return id, nil
}

// MessagePost posts a comment or internal note on a record's chatter.
func MessagePost(ctx context.Context, c *Client, model string, id int64, bodyText string, internal bool) (int64, error) {
	subtype := "mail.mt_comment"
	if internal {
		subtype = "mail.mt_note"
	}
	payload := map[string]any{
		"ids":           []int64{id},
		"body":          bodyText,
		"message_type":  "comment",
		"subtype_xmlid": subtype,
	}
	var raw json.RawMessage
	if err := c.Call(ctx, model, "message_post", payload, &raw); err != nil {
		return 0, err
	}
	return DecodeSingleID(raw)
}

// MapEnum resolves a CLI enum string through m or returns a KindConfig error.
func MapEnum(kind, val string, m map[string]string) (string, error) {
	if out, ok := m[val]; ok {
		return out, nil
	}
	return "", &Error{Kind: KindConfig, Message: fmt.Sprintf("invalid %s %q", kind, val)}
}

// Version fetches /web/version (no API key required).
func (c *Client) Version(ctx context.Context) (VersionInfo, error) {
	var v VersionInfo
	err := c.Get(ctx, "/web/version", &v)
	return v, err
}

// Whoami calls res.users/context_get, res.users/read, and /web/version to identify user and server.
func (c *Client) Whoami(ctx context.Context) (WhoamiInfo, error) {
	var w WhoamiInfo
	if err := c.Call(ctx, "res.users", "context_get", nil, &w); err != nil {
		return w, err
	}
	w.URL = c.BaseURL()
	if w.UID > 0 {
		type userRow struct {
			Name  string     `json:"name"`
			Login string     `json:"login"`
			Email OdooString `json:"email"`
		}
		var users []userRow
		if err := c.Call(ctx, "res.users", "read", map[string]any{
			"ids":    []int64{w.UID},
			"fields": []string{"name", "login", "email"},
		}, &users); err == nil && len(users) > 0 {
			w.Name = users[0].Name
			w.Login = users[0].Login
			w.Email = users[0].Email
		}
	}
	if v, err := c.Version(ctx); err == nil {
		w.Version = v.Version
	}
	return w, nil
}
