package cli

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/hanzxtf/hodoo/internal/odoo"
	"github.com/hanzxtf/hodoo/internal/output"
	"github.com/spf13/cobra"
)

var taskFields = []string{
	"id", "name", "project_id", "stage_id", "state", "priority",
	"date_deadline", "allocated_hours", "user_ids", "tag_ids",
	"parent_id", "partner_id", "milestone_id", "depend_on_ids", "dependent_ids",
}

func newTaskCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "task",
		Short: "Manage Odoo tasks",
	}
	cmd.AddCommand(
		newTaskLsCmd(app),
		newTaskShowCmd(app),
		newTaskCreateCmd(app),
		newTaskUpdateCmd(app),
		newTaskStateCmd(app, "done", "Mark a task done", "1_done"),
		newTaskStateCmd(app, "cancel", "Cancel a task", "1_canceled"),
		newTaskStateCmd(app, "reopen", "Put a task back in progress", "01_in_progress"),
		newTaskMoveCmd(app),
		newTaskCommentCmd(app),
		newTaskMessagesCmd(app),
		newTaskDepsCmd(app),
		newTaskRmCmd(app),
	)
	return cmd
}

func newTaskLsCmd(app *App) *cobra.Command {
	var projectRef, stageRef, assigneeRef, stateStr, dueBefore, parentRef, order string
	var tags []string
	var mine, openOnly, overdue bool
	var limit, offset int
	cmd := &cobra.Command{
		Use:   "ls [filter]",
		Short: "List tasks",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			var domain []any
			if len(args) == 1 {
				domain = append(domain, []any{"name", "ilike", args[0]})
			}
			if projectRef != "" {
				pid, err := ResolveID(cmd.Context(), c, "project.project", projectRef, nil)
				if err != nil {
					return err
				}
				domain = append(domain, []any{"project_id", "=", pid})
			}
			if stageRef != "" {
				sid, err := ResolveID(cmd.Context(), c, "project.task.type", stageRef, nil)
				if err != nil {
					return err
				}
				domain = append(domain, []any{"stage_id", "=", sid})
			}
			if mine {
				assigneeRef = "me"
			}
			if assigneeRef != "" {
				uid, err := ResolveUser(cmd.Context(), c, assigneeRef)
				if err != nil {
					return err
				}
				domain = append(domain, []any{"user_ids", "in", []int64{uid}})
			}
			if openOnly {
				domain = append(domain, []any{"state", "not in", []string{"1_done", "1_canceled"}})
			}
			if stateStr != "" {
				st, err := odoo.MapEnum("state", stateStr, odoo.StateToOdoo)
				if err != nil {
					return err
				}
				domain = append(domain, []any{"state", "=", st})
			}
			if len(tags) > 0 {
				tids, err := ResolveExistingTags(cmd.Context(), c, tags)
				if err != nil {
					return err
				}
				domain = append(domain, []any{"tag_ids", "in", tids})
			}
			if dueBefore != "" {
				d, err := odoo.ParseDeadline(dueBefore, time.Now())
				if err != nil {
					return &odoo.Error{Kind: odoo.KindConfig, Message: err.Error()}
				}
				domain = append(domain, []any{"date_deadline", "<=", d})
			}
			if overdue {
				domain = append(domain, []any{"date_deadline", "<", time.Now().UTC().Format("2006-01-02 15:04:05")})
			}
			if parentRef != "" {
				pid, err := ResolveID(cmd.Context(), c, "project.task", parentRef, nil)
				if err != nil {
					return err
				}
				domain = append(domain, []any{"parent_id", "=", pid})
			}
			if order == "" {
				order = "date_deadline asc, id asc"
			}
			tasks, err := odoo.SearchRead[odoo.Task](cmd.Context(), c, "project.task", domain, taskFields, limit, offset, order)
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, tasks)
			}
			now := time.Now()
			rows := make([][]string, 0, len(tasks))
			for _, t := range tasks {
				rows = append(rows, []string{
					strconv.FormatInt(t.ID, 10),
					t.Name,
					t.ProjectID.Name,
					t.StageID.Name,
					string(t.State),
					odoo.FormatRelative(string(t.DateDeadline), now),
				})
			}
			output.PrintTable(os.Stdout, []string{"ID", "NAME", "PROJECT", "STAGE", "STATE", "DUE"}, rows, app.NoHeaders)
			return nil
		},
	}
	cmd.Flags().StringVar(&projectRef, "project", "", "Filter by project (id or name)")
	cmd.Flags().StringVar(&stageRef, "stage", "", "Filter by stage (id or name)")
	cmd.Flags().StringVar(&assigneeRef, "assignee", "", "Filter by assignee (id, login, or name)")
	cmd.Flags().BoolVar(&mine, "mine", false, "Only tasks assigned to me")
	cmd.Flags().BoolVar(&openOnly, "open", false, "Only open tasks")
	cmd.Flags().StringVar(&stateStr, "state", "", "Filter by state")
	cmd.Flags().StringSliceVar(&tags, "tag", nil, "Filter by existing tag (id or name)")
	cmd.Flags().StringVar(&dueBefore, "due-before", "", "Due before (today, +7d, YYYY-MM-DD)")
	cmd.Flags().BoolVar(&overdue, "overdue", false, "Only overdue tasks")
	cmd.Flags().StringVar(&parentRef, "parent", "", "Subtasks of task (id or name)")
	cmd.Flags().StringVar(&order, "order", "", "Odoo order string")
	cmd.Flags().IntVarP(&limit, "limit", "l", 50, "Max rows (0 for unlimited)")
	cmd.Flags().IntVar(&offset, "offset", 0, "Rows to skip")
	return cmd
}

func newTaskShowCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "show <task>",
		Short: "Show one task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.task", args[0], nil)
			if err != nil {
				return err
			}
			fields := append(append([]string{}, taskFields...), "description")
			tasks, err := odoo.SearchRead[odoo.Task](cmd.Context(), c, "project.task", []any{[]any{"id", "=", id}}, fields, 1, 0, "")
			if err != nil {
				return err
			}
			if len(tasks) == 0 {
				return &odoo.Error{Kind: odoo.KindMissing, Model: "project.task", RawID: id}
			}
			t := tasks[0]
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, t)
			}
			rows := [][]string{
				{"ID", strconv.FormatInt(t.ID, 10)},
				{"Name", t.Name},
				{"Project", t.ProjectID.Name},
				{"Stage", t.StageID.Name},
				{"State", string(t.State)},
				{"Priority", string(t.Priority)},
				{"Due", odoo.FormatRelative(string(t.DateDeadline), time.Now())},
				{"Milestone", t.MilestoneID.Name},
			}
			output.PrintTable(os.Stdout, []string{"FIELD", "VALUE"}, rows, app.NoHeaders)
			return nil
		},
	}
}

type taskFieldFlags struct {
	project   string
	stage     string
	state     string
	priority  string
	assignees []string
	unassign  bool
	customer  string
	due       string
	hours     float64
	tags      []string
	clearTags bool
	parent    string
	dependsOn []string
	milestone string
	desc      string
}

func addTaskFieldFlags(cmd *cobra.Command, f *taskFieldFlags) {
	cmd.Flags().StringVar(&f.project, "project", "", "Project (id or name)")
	cmd.Flags().StringVar(&f.stage, "stage", "", "Stage (id or name)")
	cmd.Flags().StringVar(&f.state, "state", "", "State (in-progress, changes-requested, approved, done, canceled, waiting)")
	cmd.Flags().StringVar(&f.priority, "priority", "", "Priority (low, medium, high, urgent)")
	cmd.Flags().StringSliceVar(&f.assignees, "assignee", nil, "Assignee (id, login, name, or me)")
	cmd.Flags().BoolVar(&f.unassign, "unassign", false, "Drop all assignees")
	cmd.Flags().StringVar(&f.customer, "customer", "", "Customer contact (id or name)")
	cmd.Flags().StringVar(&f.due, "due", "", "Deadline (today, +3d, YYYY-MM-DD)")
	cmd.Flags().Float64Var(&f.hours, "hours", 0, "Planned hours")
	cmd.Flags().StringSliceVar(&f.tags, "tag", nil, "Tag (id or name; creates if missing)")
	cmd.Flags().BoolVar(&f.clearTags, "clear-tags", false, "Drop all tags")
	cmd.Flags().StringVar(&f.parent, "parent", "", "Parent task (id or name)")
	cmd.Flags().StringSliceVar(&f.dependsOn, "depends-on", nil, "Blocking task (id or name)")
	cmd.Flags().StringVar(&f.milestone, "milestone", "", "Milestone (id or name)")
	cmd.Flags().StringVar(&f.desc, "description", "", "HTML description (or - for stdin)")
}

func (f *taskFieldFlags) toVals(cmd *cobra.Command, c *odoo.Client, dryRun bool) (map[string]any, error) {
	vals := map[string]any{}
	var projectID int64
	if f.project != "" {
		pid, err := ResolveID(cmd.Context(), c, "project.project", f.project, nil)
		if err != nil {
			return nil, err
		}
		projectID = pid
		vals["project_id"] = pid
	}
	if f.stage != "" {
		var extra []any
		if projectID > 0 {
			extra = []any{[]any{"project_ids", "in", []int64{projectID}}}
		}
		sid, err := ResolveID(cmd.Context(), c, "project.task.type", f.stage, extra)
		if err != nil {
			return nil, err
		}
		vals["stage_id"] = sid
	}
	if f.state != "" {
		st, err := odoo.MapEnum("state", f.state, odoo.StateToOdoo)
		if err != nil {
			return nil, err
		}
		vals["state"] = st
	}
	if f.priority != "" {
		p, err := odoo.MapEnum("priority", f.priority, odoo.PriorityToOdoo)
		if err != nil {
			return nil, err
		}
		vals["priority"] = p
	}
	if f.unassign {
		vals["user_ids"] = []int64{}
	} else if len(f.assignees) > 0 {
		var uids []int64
		for _, a := range f.assignees {
			uid, err := ResolveUser(cmd.Context(), c, a)
			if err != nil {
				return nil, err
			}
			uids = append(uids, uid)
		}
		vals["user_ids"] = uids
	}
	if f.customer != "" {
		cid, err := ResolveID(cmd.Context(), c, "res.partner", f.customer, nil)
		if err != nil {
			return nil, err
		}
		vals["partner_id"] = cid
	}
	if f.due != "" {
		d, err := odoo.ParseDeadline(f.due, time.Now())
		if err != nil {
			return nil, &odoo.Error{Kind: odoo.KindConfig, Message: err.Error()}
		}
		vals["date_deadline"] = d
	}
	if cmd.Flags().Changed("hours") {
		vals["allocated_hours"] = f.hours
	}
	if f.clearTags {
		vals["tag_ids"] = []int64{}
	} else if len(f.tags) > 0 {
		var tids []int64
		for _, t := range f.tags {
			tid, _, err := ResolveOrCreateTag(cmd.Context(), c, t, dryRun)
			if err != nil {
				return nil, err
			}
			tids = append(tids, tid)
		}
		vals["tag_ids"] = tids
	}
	if f.parent != "" {
		pid, err := ResolveID(cmd.Context(), c, "project.task", f.parent, nil)
		if err != nil {
			return nil, err
		}
		vals["parent_id"] = pid
	}
	if len(f.dependsOn) > 0 {
		var dids []int64
		for _, d := range f.dependsOn {
			did, err := ResolveID(cmd.Context(), c, "project.task", d, nil)
			if err != nil {
				return nil, err
			}
			dids = append(dids, did)
		}
		vals["depend_on_ids"] = dids
	}
	if f.milestone != "" {
		var extra []any
		if projectID > 0 {
			extra = []any{[]any{"project_id", "=", projectID}}
		}
		mid, err := ResolveID(cmd.Context(), c, "project.milestone", f.milestone, extra)
		if err != nil {
			return nil, err
		}
		vals["milestone_id"] = mid
	}
	if f.desc != "" {
		txt, err := readTextOrStdin(f.desc)
		if err != nil {
			return nil, err
		}
		vals["description"] = txt
	}
	return vals, nil
}

func newTaskCreateCmd(app *App) *cobra.Command {
	var name string
	var f taskFieldFlags
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a task",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			vals, err := f.toVals(cmd, c, app.DryRun)
			if err != nil {
				return err
			}
			vals["name"] = name
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.task", "vals": vals})
			}
			id, err := odoo.Create(cmd.Context(), c, "project.task", vals)
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": id})
			}
			if !app.Quiet {
				fmt.Fprintf(os.Stderr, "created task %d\n", id)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Task title")
	_ = cmd.MarkFlagRequired("name")
	addTaskFieldFlags(cmd, &f)
	return cmd
}

func newTaskUpdateCmd(app *App) *cobra.Command {
	var f taskFieldFlags
	cmd := &cobra.Command{
		Use:   "update <task>",
		Short: "Update a task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.task", args[0], nil)
			if err != nil {
				return err
			}
			vals, err := f.toVals(cmd, c, app.DryRun)
			if err != nil {
				return err
			}
			if len(vals) == 0 {
				return &odoo.Error{Kind: odoo.KindConfig, Message: "no fields to update"}
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.task", "id": id, "vals": vals})
			}
			if err := odoo.Write(cmd.Context(), c, "project.task", []int64{id}, vals); err != nil {
				return err
			}
			// Warn if Odoo's compute overrode a requested state (e.g. open blockers -> 04_waiting_normal).
			if wantState, ok := vals["state"].(string); ok && !app.Quiet {
				after, err := odoo.SearchRead[odoo.Task](cmd.Context(), c, "project.task", []any{[]any{"id", "=", id}}, []string{"state"}, 1, 0, "")
				if err == nil && len(after) == 1 && string(after[0].State) != wantState {
					fmt.Fprintf(os.Stderr, "note: task %d state is %s (requested %s; open dependencies force waiting)\n", id, after[0].State, wantState)
				}
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": id, "ok": true})
			}
			if !app.Quiet {
				fmt.Fprintf(os.Stderr, "updated task %d\n", id)
			}
			return nil
		},
	}
	addTaskFieldFlags(cmd, &f)
	return cmd
}

func newTaskStateCmd(app *App, use, short, odooState string) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <task>",
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.task", args[0], nil)
			if err != nil {
				return err
			}
			vals := map[string]any{"state": odooState}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.task", "id": id, "vals": vals})
			}
			if err := odoo.Write(cmd.Context(), c, "project.task", []int64{id}, vals); err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": id, "ok": true})
			}
			return nil
		},
	}
}

func newTaskMoveCmd(app *App) *cobra.Command {
	var stageRef string
	cmd := &cobra.Command{
		Use:   "move <task>",
		Short: "Move a task to another stage",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.task", args[0], nil)
			if err != nil {
				return err
			}
			sid, err := ResolveID(cmd.Context(), c, "project.task.type", stageRef, nil)
			if err != nil {
				return err
			}
			vals := map[string]any{"stage_id": sid}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.task", "id": id, "vals": vals})
			}
			if err := odoo.Write(cmd.Context(), c, "project.task", []int64{id}, vals); err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": id, "ok": true})
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&stageRef, "stage", "", "Target stage (id or name)")
	_ = cmd.MarkFlagRequired("stage")
	return cmd
}

func newTaskCommentCmd(app *App) *cobra.Command {
	var body string
	var internal bool
	cmd := &cobra.Command{
		Use:   "comment <task>",
		Short: "Post a message on a task's chatter",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			txt, err := readTextOrStdin(body)
			if err != nil {
				return err
			}
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.task", args[0], nil)
			if err != nil {
				return err
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.task", "id": id, "body": txt, "internal": internal})
			}
			mid, err := odoo.MessagePost(cmd.Context(), c, "project.task", id, txt, internal)
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": mid})
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&body, "body", "", "Message text (or - for stdin)")
	cmd.Flags().BoolVar(&internal, "internal", false, "Internal note")
	_ = cmd.MarkFlagRequired("body")
	return cmd
}

func newTaskMessagesCmd(app *App) *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "messages <task>",
		Short: "Show a task's chatter",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.task", args[0], nil)
			if err != nil {
				return err
			}
			msgs, err := odoo.SearchRead[odoo.ChatterMessage](cmd.Context(), c, "mail.message",
				[]any{[]any{"model", "=", "project.task"}, []any{"res_id", "=", id}},
				[]string{"id", "date", "author_id", "body", "message_type", "subtype_id"}, limit, 0, "id asc")
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, msgs)
			}
			rows := make([][]string, 0, len(msgs))
			for _, m := range msgs {
				rows = append(rows, []string{strconv.FormatInt(m.ID, 10), string(m.Date), m.AuthorID.Name, string(m.Body)})
			}
			output.PrintTable(os.Stdout, []string{"ID", "DATE", "AUTHOR", "BODY"}, rows, app.NoHeaders)
			return nil
		},
	}
	cmd.Flags().IntVarP(&limit, "limit", "l", 20, "Max messages")
	return cmd
}

func newTaskDepsCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "deps <task>",
		Short: "Show what a task waits on and what waits on it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.task", args[0], nil)
			if err != nil {
				return err
			}
			tasks, err := odoo.SearchRead[odoo.Task](cmd.Context(), c, "project.task", []any{[]any{"id", "=", id}}, []string{"id", "name", "depend_on_ids", "dependent_ids"}, 1, 0, "")
			if err != nil {
				return err
			}
			if len(tasks) == 0 {
				return &odoo.Error{Kind: odoo.KindMissing, Model: "project.task", RawID: id}
			}
			t := tasks[0]
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": t.ID, "depend_on_ids": t.DependOnIDs, "dependent_ids": t.DependentIDs})
			}
			fmt.Printf("Blocked by: %v\nBlocks:     %v\n", t.DependOnIDs, t.DependentIDs)
			return nil
		},
	}
}

func newTaskRmCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "rm <task>",
		Short: "Delete a task (cascades to subtasks)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.task", args[0], nil)
			if err != nil {
				return err
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.task", "deleted": id, "cascades": []string{"subtasks"}})
			}
			if err := app.confirmDelete(fmt.Sprintf("task %d (cascades to subtasks)", id)); err != nil {
				return err
			}
			if err := odoo.Unlink(cmd.Context(), c, "project.task", []int64{id}); err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"deleted": id, "ok": true})
			}
			if !app.Quiet {
				fmt.Fprintf(os.Stderr, "deleted task %d\n", id)
			}
			return nil
		},
	}
}
