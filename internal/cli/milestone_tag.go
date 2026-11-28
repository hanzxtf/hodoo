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

func newMilestoneCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "milestone", Short: "Manage project milestones"}
	cmd.AddCommand(
		newMilestoneLsCmd(app),
		newMilestoneCreateCmd(app),
		newMilestoneReachedCmd(app),
		newMilestoneRmCmd(app),
	)
	return cmd
}

func newMilestoneLsCmd(app *App) *cobra.Command {
	var projectRef string
	cmd := &cobra.Command{
		Use:   "ls",
		Short: "List a project's milestones",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			pid, err := ResolveID(cmd.Context(), c, "project.project", projectRef, nil)
			if err != nil {
				return err
			}
			ms, err := odoo.SearchRead[odoo.Milestone](cmd.Context(), c, "project.milestone",
				[]any{[]any{"project_id", "=", pid}},
				[]string{"id", "name", "project_id", "deadline", "is_reached"}, 0, 0, "deadline asc, id asc")
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, ms)
			}
			rows := make([][]string, 0, len(ms))
			for _, m := range ms {
				due := string(m.Deadline)
				if due == "" {
					due = "-"
				}
				rows = append(rows, []string{
					strconv.FormatInt(m.ID, 10),
					m.Name,
					due,
					strconv.FormatBool(m.IsReached),
				})
			}
			output.PrintTable(os.Stdout, []string{"ID", "NAME", "DEADLINE", "REACHED"}, rows, app.NoHeaders)
			return nil
		},
	}
	cmd.Flags().StringVar(&projectRef, "project", "", "Project (id or name)")
	_ = cmd.MarkFlagRequired("project")
	return cmd
}

func newMilestoneCreateCmd(app *App) *cobra.Command {
	var projectRef, name, due string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a milestone",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			pid, err := ResolveID(cmd.Context(), c, "project.project", projectRef, nil)
			if err != nil {
				return err
			}
			vals := map[string]any{"project_id": pid, "name": name}
			if due != "" {
				d, err := odoo.ParseDate(due, time.Now())
				if err != nil {
					return &odoo.Error{Kind: odoo.KindConfig, Message: err.Error()}
				}
				vals["deadline"] = d
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.milestone", "vals": vals})
			}
			id, err := odoo.Create(cmd.Context(), c, "project.milestone", vals)
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": id})
			}
			if !app.Quiet {
				fmt.Fprintf(os.Stderr, "created milestone %d\n", id)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&projectRef, "project", "", "Project (id or name)")
	cmd.Flags().StringVar(&name, "name", "", "Milestone name")
	cmd.Flags().StringVar(&due, "due", "", "Deadline, e.g. 2026-12-01")
	_ = cmd.MarkFlagRequired("project")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}

func newMilestoneReachedCmd(app *App) *cobra.Command {
	var undo bool
	cmd := &cobra.Command{
		Use:   "reached <milestone-id>",
		Short: "Mark a milestone reached (or unreached with --undo)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return &odoo.Error{Kind: odoo.KindConfig, Message: "invalid milestone id: " + args[0]}
			}
			vals := map[string]any{"is_reached": !undo}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.milestone", "id": id, "vals": vals})
			}
			c, err := app.client(true)
			if err != nil {
				return err
			}
			if err := odoo.Write(cmd.Context(), c, "project.milestone", []int64{id}, vals); err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"id": id, "ok": true})
			}
			if !app.Quiet {
				fmt.Fprintf(os.Stderr, "updated milestone %d\n", id)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&undo, "undo", false, "Mark unreached")
	return cmd
}

func newMilestoneRmCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "rm <milestone-id>",
		Short: "Delete a milestone",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return &odoo.Error{Kind: odoo.KindConfig, Message: "invalid milestone id: " + args[0]}
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{"dry_run": true, "model": "project.milestone", "deleted": id})
			}
			if err := app.confirmDelete(fmt.Sprintf("milestone %d", id)); err != nil {
				return err
			}
			c, err := app.client(true)
			if err != nil {
				return err
			}
			if err := odoo.Unlink(cmd.Context(), c, "project.milestone", []int64{id}); err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"deleted": id, "ok": true})
			}
			if !app.Quiet {
				fmt.Fprintf(os.Stderr, "deleted milestone %d\n", id)
			}
			return nil
		},
	}
}

func newTagCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "tag", Short: "List project/task tags"}
	cmd.AddCommand(&cobra.Command{
		Use:   "ls",
		Short: "List tags",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			tags, err := odoo.SearchRead[odoo.Tag](cmd.Context(), c, "project.tags", nil, []string{"id", "name", "color"}, 0, 0, "name asc")
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, tags)
			}
			rows := make([][]string, 0, len(tags))
			for _, t := range tags {
				rows = append(rows, []string{strconv.FormatInt(t.ID, 10), t.Name, strconv.Itoa(t.Color)})
			}
			output.PrintTable(os.Stdout, []string{"ID", "NAME", "COLOR"}, rows, app.NoHeaders)
			return nil
		},
	})
	return cmd
}

func newCompletionsCmd(root *cobra.Command) *cobra.Command {
	return &cobra.Command{
		Use:       "completions <bash|zsh|fish|powershell>",
		Short:     "Print shell completion script",
		Args:      cobra.ExactArgs(1),
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return root.GenBashCompletionV2(os.Stdout, true)
			case "zsh":
				return root.GenZshCompletion(os.Stdout)
			case "fish":
				return root.GenFishCompletion(os.Stdout, true)
			case "powershell":
				return root.GenPowerShellCompletionWithDesc(os.Stdout)
			default:
				return &odoo.Error{Kind: odoo.KindConfig, Message: "unsupported shell: " + args[0]}
			}
		},
	}
}
