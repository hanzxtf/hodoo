package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/hanzxtf/hodoo/internal/odoo"
	"github.com/hanzxtf/hodoo/internal/output"
	"github.com/spf13/cobra"
)

var projectFields = []string{
	"id", "name", "active", "stage_id", "user_id", "partner_id",
	"privacy_visibility", "tag_ids", "type_ids", "task_count",
	"allow_milestones", "allow_task_dependencies", "date_start", "date", "description",
}

func newProjectCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "Manage Odoo projects, project stages, and task stages",
	}
	cmd.AddCommand(
		newProjectLsCmd(app),
		newProjectShowCmd(app),
		newProjectCreateCmd(app),
		newProjectUpdateCmd(app),
		newProjectRmCmd(app),
		newProjectAttachCmd(app),
		newProjectDetachCmd(app),
		newProjectCommentCmd(app),
		newProjectStagesCmd(app),
		newProjectTaskStagesCmd(app),
	)
	return cmd
}

func newProjectLsCmd(app *App) *cobra.Command {
	var customerRef, managerRef, stageRef, order string
	var tags []string
	var mine bool
	var limit, offset int
	cmd := &cobra.Command{
		Use:   "ls [filter]",
		Short: "List projects",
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
			if customerRef != "" {
				pid, err := ResolveID(cmd.Context(), c, "res.partner", customerRef, nil)
				if err != nil {
					return err
				}
				domain = append(domain, []any{"partner_id", "=", pid})
			}
			if mine {
				managerRef = "me"
			}
			if managerRef != "" {
				uid, err := ResolveUser(cmd.Context(), c, managerRef)
				if err != nil {
					return err
				}
				domain = append(domain, []any{"user_id", "=", uid})
			}
			if stageRef != "" {
				sid, err := ResolveID(cmd.Context(), c, "project.project.stage", stageRef, nil)
				if err != nil {
					return err
				}
				domain = append(domain, []any{"stage_id", "=", sid})
			}
			if len(tags) > 0 {
				tids, err := ResolveExistingTags(cmd.Context(), c, tags)
				if err != nil {
					return err
				}
				domain = append(domain, []any{"tag_ids", "in", tids})
			}
			if order == "" {
				order = "id asc"
			}
			projects, err := odoo.SearchRead[odoo.Project](cmd.Context(), c, "project.project", domain, projectFields, limit, offset, order)
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, projects)
			}
			rows := make([][]string, 0, len(projects))
			for _, p := range projects {
				stage := p.StageID.Name
				if stage == "" {
					stage = "-"
				}
				rows = append(rows, []string{
					strconv.FormatInt(p.ID, 10),
					p.Name,
					stage,
					p.PartnerID.Name,
					p.UserID.Name,
					strconv.Itoa(p.TaskCount),
				})
			}
			output.PrintTable(os.Stdout, []string{"ID", "NAME", "STAGE", "CUSTOMER", "MANAGER", "TASKS"}, rows, app.NoHeaders)
			return nil
		},
	}
	cmd.Flags().StringVar(&customerRef, "customer", "", "Filter by customer (id or name)")
	cmd.Flags().StringVar(&managerRef, "manager", "", "Filter by manager (id, login, or name)")
	cmd.Flags().StringVar(&stageRef, "stage", "", "Filter by stage (id or name)")
	cmd.Flags().StringSliceVar(&tags, "tag", nil, "Filter by existing tag (id or name)")
	cmd.Flags().BoolVar(&mine, "mine", false, "Only projects I manage")
	cmd.Flags().StringVar(&order, "order", "", "Odoo order string")
	cmd.Flags().IntVarP(&limit, "limit", "l", 50, "Max rows (0 for unlimited)")
	cmd.Flags().IntVar(&offset, "offset", 0, "Rows to skip")
	return cmd
}

func newProjectShowCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "show <project>",
		Short: "Show one project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.project", args[0], nil)
			if err != nil {
				return err
			}
			projs, err := odoo.SearchRead[odoo.Project](cmd.Context(), c, "project.project", []any{[]any{"id", "=", id}}, projectFields, 1, 0, "")
			if err != nil {
				return err
			}
			if len(projs) == 0 {
				return &odoo.Error{Kind: odoo.KindMissing, Model: "project.project", RawID: id}
			}
			p := projs[0]
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, p)
			}
			rows := [][]string{
				{"ID", strconv.FormatInt(p.ID, 10)},
				{"Name", p.Name},
				{"Stage", p.StageID.Name},
				{"Customer", p.PartnerID.Name},
				{"Manager", p.UserID.Name},
				{"Visibility", string(p.PrivacyVisibility)},
				{"Tasks", strconv.Itoa(p.TaskCount)},
				{"Start", string(p.DateStart)},
				{"End", string(p.Date)},
			}
			output.PrintTable(os.Stdout, []string{"FIELD", "VALUE"}, rows, app.NoHeaders)
			return nil
		},
	}
}

type projectFieldFlags struct {
	visibility   string
	customer     string
	manager      string
	stage        string
	description  string
	tags         []string
	start        string
	end          string
	milestones   bool
	noMilestones bool
	deps         bool
	noDeps       bool
}

func addProjectFieldFlags(cmd *cobra.Command, f *projectFieldFlags) {
	cmd.Flags().StringVar(&f.visibility, "visibility", "", "followers|invited-users|employees|portal")
	cmd.Flags().StringVar(&f.customer, "customer", "", "Customer (id or name)")
	cmd.Flags().StringVar(&f.manager, "manager", "", "Manager (id, login, or name)")
	cmd.Flags().StringVar(&f.stage, "stage", "", "Project stage (id or name)")
	cmd.Flags().StringVar(&f.description, "description", "", "HTML description (or - for stdin)")
	cmd.Flags().StringSliceVar(&f.tags, "tag", nil, "Tag (id or name; creates if missing)")
	cmd.Flags().StringVar(&f.start, "start", "", "Start date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&f.end, "end", "", "End date (YYYY-MM-DD)")
	cmd.Flags().BoolVar(&f.milestones, "milestones", false, "Enable milestones")
	cmd.Flags().BoolVar(&f.noMilestones, "no-milestones", false, "Disable milestones")
	cmd.Flags().BoolVar(&f.deps, "dependencies", false, "Enable task dependencies")
	cmd.Flags().BoolVar(&f.noDeps, "no-dependencies", false, "Disable task dependencies")
}

func (f *projectFieldFlags) toVals(cmd *cobra.Command, c *odoo.Client, dryRun bool) (map[string]any, error) {
	vals := map[string]any{}
	if f.visibility != "" {
		v, err := odoo.MapEnum("visibility", f.visibility, odoo.VisibilityToOdoo)
		if err != nil {
			return nil, err
		}
		vals["privacy_visibility"] = v
	}
	if f.customer != "" {
		id, err := ResolveID(cmd.Context(), c, "res.partner", f.customer, nil)
		if err != nil {
			return nil, err
		}
		vals["partner_id"] = id
	}
	if f.manager != "" {
		id, err := ResolveUser(cmd.Context(), c, f.manager)
		if err != nil {
			return nil, err
		}
		vals["user_id"] = id
	}
	if f.stage != "" {
		id, err := ResolveID(cmd.Context(), c, "project.project.stage", f.stage, nil)
		if err != nil {
			return nil, err
		}
		vals["stage_id"] = id
	}
	if f.description != "" {
		txt, err := readTextOrStdin(f.description)
		if err != nil {
			return nil, err
		}
		vals["description"] = txt
	}
	if len(f.tags) > 0 {
		tids := make([]int64, 0, len(f.tags))
		for _, t := range f.tags {
			tid, _, err := ResolveOrCreateTag(cmd.Context(), c, t, dryRun)
			if err != nil {
				return nil, err
			}
			tids = append(tids, tid)
		}
		vals["tag_ids"] = tids
	}
	if f.start != "" {
		d, err := odoo.ParseDate(f.start, time.Now())
		if err != nil {
			return nil, &odoo.Error{Kind: odoo.KindConfig, Message: err.Error()}
		}
		vals["date_start"] = d
	}
	if f.end != "" {
		d, err := odoo.ParseDate(f.end, time.Now())
		if err != nil {
			return nil, &odoo.Error{Kind: odoo.KindConfig, Message: err.Error()}
		}
		vals["date"] = d
	}
	if f.milestones {
		vals["allow_milestones"] = true
	} else if f.noMilestones {
		vals["allow_milestones"] = false
	}
	if f.deps {
		vals["allow_task_dependencies"] = true
	} else if f.noDeps {
		vals["allow_task_dependencies"] = false
	}
	return vals, nil
}

func newProjectCreateCmd(app *App) *cobra.Command {
	var name, tmpl string
	var f projectFieldFlags
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a project",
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
			if tmpl != "" {
				tid, err := ResolveID(cmd.Context(), c, "project.project", tmpl, nil)
				if err != nil {
					return err
				}
				if app.DryRun {
					return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.project", "template": tid, "vals": vals})
				}
				var rawID json.RawMessage
				if err := c.Call(cmd.Context(), "project.project", "action_create_from_template", map[string]any{"ids": []int64{tid}, "vals": vals}, &rawID); err != nil {
					return err
				}
				newID, err := odoo.DecodeSingleID(rawID)
				if err != nil {
					return err
				}
				if app.mode() == output.ModeJSON {
					return output.PrintJSON(os.Stdout, map[string]any{"id": newID})
				}
				if !app.Quiet {
					fmt.Fprintf(os.Stderr, "created project %d\n", newID)
				}
				return nil
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.project", "vals": vals})
			}
			id, err := odoo.Create(cmd.Context(), c, "project.project", vals)
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": id})
			}
			if !app.Quiet {
				fmt.Fprintf(os.Stderr, "created project %d\n", id)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Project name")
	cmd.Flags().StringVar(&tmpl, "template", "", "Template project (id or name)")
	_ = cmd.MarkFlagRequired("name")
	addProjectFieldFlags(cmd, &f)
	return cmd
}

func newProjectUpdateCmd(app *App) *cobra.Command {
	var f projectFieldFlags
	cmd := &cobra.Command{
		Use:   "update <project>",
		Short: "Update a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.project", args[0], nil)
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
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.project", "id": id, "vals": vals})
			}
			if err := odoo.Write(cmd.Context(), c, "project.project", []int64{id}, vals); err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": id, "ok": true})
			}
			if !app.Quiet {
				fmt.Fprintf(os.Stderr, "updated project %d\n", id)
			}
			return nil
		},
	}
	addProjectFieldFlags(cmd, &f)
	return cmd
}

func newProjectRmCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "rm <project>",
		Short: "Delete a project (cascades to tasks and milestones)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.project", args[0], nil)
			if err != nil {
				return err
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.project", "deleted": id, "cascades": []string{"tasks", "milestones"}})
			}
			if err := app.confirmDelete(fmt.Sprintf("project %d (cascades to tasks and milestones)", id)); err != nil {
				return err
			}
			if err := odoo.Unlink(cmd.Context(), c, "project.project", []int64{id}); err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"deleted": id, "ok": true})
			}
			if !app.Quiet {
				fmt.Fprintf(os.Stderr, "deleted project %d\n", id)
			}
			return nil
		},
	}
}

func newProjectAttachCmd(app *App) *cobra.Command {
	var stages []string
	cmd := &cobra.Command{
		Use:   "attach <project>",
		Short: "Attach a shared task stage to a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return linkTaskStages(app, cmd, args[0], stages, 4)
		},
	}
	cmd.Flags().StringSliceVar(&stages, "task-stage", nil, "Task stage (id or name)")
	_ = cmd.MarkFlagRequired("task-stage")
	return cmd
}

func newProjectDetachCmd(app *App) *cobra.Command {
	var stages []string
	cmd := &cobra.Command{
		Use:   "detach <project>",
		Short: "Detach a task stage from a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return linkTaskStages(app, cmd, args[0], stages, 3)
		},
	}
	cmd.Flags().StringSliceVar(&stages, "task-stage", nil, "Task stage (id or name)")
	_ = cmd.MarkFlagRequired("task-stage")
	return cmd
}

func linkTaskStages(app *App, cmd *cobra.Command, projectRef string, stages []string, op int) error {
	c, err := app.client(true)
	if err != nil {
		return err
	}
	pid, err := ResolveID(cmd.Context(), c, "project.project", projectRef, nil)
	if err != nil {
		return err
	}
	var cmds [][]any
	for _, s := range stages {
		sid, err := ResolveID(cmd.Context(), c, "project.task.type", s, nil)
		if err != nil {
			return err
		}
		cmds = append(cmds, []any{op, sid, 0})
	}
	vals := map[string]any{"type_ids": cmds}
	if app.DryRun {
		return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.project", "id": pid, "vals": vals})
	}
	if err := odoo.Write(cmd.Context(), c, "project.project", []int64{pid}, vals); err != nil {
		return err
	}
	if app.mode() == output.ModeJSON {
		return output.PrintJSON(os.Stdout, map[string]any{"id": pid, "ok": true})
	}
	return nil
}

func newProjectCommentCmd(app *App) *cobra.Command {
	var body string
	var internal bool
	cmd := &cobra.Command{
		Use:   "comment <project>",
		Short: "Post a message on a project's chatter",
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
			pid, err := ResolveID(cmd.Context(), c, "project.project", args[0], nil)
			if err != nil {
				return err
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.project", "id": pid, "body": txt, "internal": internal})
			}
			mid, err := odoo.MessagePost(cmd.Context(), c, "project.project", pid, txt, internal)
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": mid})
			}
			if !app.Quiet {
				fmt.Fprintf(os.Stderr, "posted message %d\n", mid)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&body, "body", "", "Message text (or - for stdin)")
	cmd.Flags().BoolVar(&internal, "internal", false, "Internal note")
	_ = cmd.MarkFlagRequired("body")
	return cmd
}

func newProjectStagesCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "stages", Short: "Manage project.project.stage"}

	var limit int
	ls := &cobra.Command{
		Use:   "ls",
		Short: "List project stages",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			stages, err := odoo.SearchRead[odoo.ProjectStage](cmd.Context(), c, "project.project.stage", nil, []string{"id", "name", "sequence", "fold"}, limit, 0, "sequence asc")
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, stages)
			}
			rows := make([][]string, 0, len(stages))
			for _, s := range stages {
				rows = append(rows, []string{strconv.FormatInt(s.ID, 10), s.Name, strconv.Itoa(s.Sequence), strconv.FormatBool(s.Fold)})
			}
			output.PrintTable(os.Stdout, []string{"ID", "NAME", "SEQ", "FOLD"}, rows, app.NoHeaders)
			return nil
		},
	}
	ls.Flags().IntVarP(&limit, "limit", "l", 0, "Max rows (0 = all)")

	var cName string
	var cSeq int
	var cFold bool
	create := &cobra.Command{
		Use:   "create",
		Short: "Create a project stage",
		RunE: func(cmd *cobra.Command, args []string) error {
			vals := map[string]any{"name": cName}
			if cmd.Flags().Changed("sequence") {
				vals["sequence"] = cSeq
			}
			if cFold {
				vals["fold"] = true
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.project.stage", "vals": vals})
			}
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := odoo.Create(cmd.Context(), c, "project.project.stage", vals)
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": id})
			}
			return nil
		},
	}
	create.Flags().StringVar(&cName, "name", "", "Stage name")
	create.Flags().IntVar(&cSeq, "sequence", 10, "Sort order")
	create.Flags().BoolVar(&cFold, "fold", false, "Fold in kanban")
	_ = create.MarkFlagRequired("name")

	var uName string
	var uSeq int
	var uFold, uUnfold bool
	update := &cobra.Command{
		Use:   "update <stage>",
		Short: "Update a project stage",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.project.stage", args[0], nil)
			if err != nil {
				return err
			}
			vals := map[string]any{}
			if uName != "" {
				vals["name"] = uName
			}
			if cmd.Flags().Changed("sequence") {
				vals["sequence"] = uSeq
			}
			if uFold {
				vals["fold"] = true
			} else if uUnfold {
				vals["fold"] = false
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.project.stage", "id": id, "vals": vals})
			}
			if err := odoo.Write(cmd.Context(), c, "project.project.stage", []int64{id}, vals); err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": id, "ok": true})
			}
			return nil
		},
	}
	update.Flags().StringVar(&uName, "name", "", "New name")
	update.Flags().IntVar(&uSeq, "sequence", 0, "New sequence")
	update.Flags().BoolVar(&uFold, "fold", false, "Fold")
	update.Flags().BoolVar(&uUnfold, "unfold", false, "Unfold")

	rm := &cobra.Command{
		Use:   "rm <stage>",
		Short: "Delete a project stage (refused while a project is in it)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.project.stage", args[0], nil)
			if err != nil {
				return err
			}
			n, err := odoo.SearchCount(cmd.Context(), c, "project.project", []any{[]any{"stage_id", "=", id}})
			if err != nil {
				return err
			}
			if n > 0 {
				return &odoo.Error{Kind: odoo.KindConfig, Message: fmt.Sprintf("cannot delete project stage %d: %d project(s) still in it", id, n)}
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.project.stage", "deleted": id})
			}
			if err := app.confirmDelete(fmt.Sprintf("project stage %d", id)); err != nil {
				return err
			}
			if err := odoo.Unlink(cmd.Context(), c, "project.project.stage", []int64{id}); err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"deleted": id, "ok": true})
			}
			return nil
		},
	}

	cmd.AddCommand(ls, create, update, rm)
	return cmd
}

func newProjectTaskStagesCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "task-stages", Short: "Manage project.task.type (kanban columns)"}

	ls := &cobra.Command{
		Use:   "ls <project>",
		Short: "List task stages for a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			pid, err := ResolveID(cmd.Context(), c, "project.project", args[0], nil)
			if err != nil {
				return err
			}
			stages, err := odoo.SearchRead[odoo.TaskStage](cmd.Context(), c, "project.task.type", []any{[]any{"project_ids", "in", []int64{pid}}}, []string{"id", "name", "sequence", "fold", "project_ids"}, 0, 0, "sequence asc")
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, stages)
			}
			rows := make([][]string, 0, len(stages))
			for _, s := range stages {
				rows = append(rows, []string{strconv.FormatInt(s.ID, 10), s.Name, strconv.Itoa(s.Sequence), strconv.FormatBool(s.Fold)})
			}
			output.PrintTable(os.Stdout, []string{"ID", "NAME", "SEQ", "FOLD"}, rows, app.NoHeaders)
			return nil
		},
	}

	var cName, cProj string
	var cSeq int
	var cFold bool
	create := &cobra.Command{
		Use:   "create",
		Short: "Create a task stage",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			vals := map[string]any{"name": cName}
			if cProj != "" {
				pid, err := ResolveID(cmd.Context(), c, "project.project", cProj, nil)
				if err != nil {
					return err
				}
				vals["project_ids"] = []int64{pid}
			}
			if cmd.Flags().Changed("sequence") {
				vals["sequence"] = cSeq
			}
			if cFold {
				vals["fold"] = true
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.task.type", "vals": vals})
			}
			id, err := odoo.Create(cmd.Context(), c, "project.task.type", vals)
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": id})
			}
			return nil
		},
	}
	create.Flags().StringVar(&cName, "name", "", "Stage name")
	create.Flags().StringVar(&cProj, "project", "", "Attach to project (id or name)")
	create.Flags().IntVar(&cSeq, "sequence", 10, "Sort order")
	create.Flags().BoolVar(&cFold, "fold", false, "Fold in kanban")
	_ = create.MarkFlagRequired("name")

	var uName string
	var uSeq int
	var uFold, uUnfold bool
	update := &cobra.Command{
		Use:   "update <stage>",
		Short: "Update a task stage",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.task.type", args[0], nil)
			if err != nil {
				return err
			}
			vals := map[string]any{}
			if uName != "" {
				vals["name"] = uName
			}
			if cmd.Flags().Changed("sequence") {
				vals["sequence"] = uSeq
			}
			if uFold {
				vals["fold"] = true
			} else if uUnfold {
				vals["fold"] = false
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.task.type", "id": id, "vals": vals})
			}
			if err := odoo.Write(cmd.Context(), c, "project.task.type", []int64{id}, vals); err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": id, "ok": true})
			}
			return nil
		},
	}
	update.Flags().StringVar(&uName, "name", "", "New name")
	update.Flags().IntVar(&uSeq, "sequence", 0, "New sequence")
	update.Flags().BoolVar(&uFold, "fold", false, "Fold")
	update.Flags().BoolVar(&uUnfold, "unfold", false, "Unfold")

	rm := &cobra.Command{
		Use:   "rm <stage>",
		Short: "Delete a task stage (refused while a task is in it)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			id, err := ResolveID(cmd.Context(), c, "project.task.type", args[0], nil)
			if err != nil {
				return err
			}
			n, err := odoo.SearchCount(cmd.Context(), c, "project.task", []any{[]any{"stage_id", "=", id}})
			if err != nil {
				return err
			}
			if n > 0 {
				return &odoo.Error{Kind: odoo.KindConfig, Message: fmt.Sprintf("cannot delete task stage %d: %d task(s) still in it", id, n)}
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.task.type", "deleted": id})
			}
			if err := app.confirmDelete(fmt.Sprintf("task stage %d", id)); err != nil {
				return err
			}
			if err := odoo.Unlink(cmd.Context(), c, "project.task.type", []int64{id}); err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"deleted": id, "ok": true})
			}
			return nil
		},
	}

	cmd.AddCommand(ls, create, update, rm)
	return cmd
}
