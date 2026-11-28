package cli

import (
	"os"
	"strconv"

	"github.com/hanzxtf/hodoo/internal/odoo"
	"github.com/hanzxtf/hodoo/internal/output"
	"github.com/hanzxtf/hodoo/internal/tui"
	"github.com/spf13/cobra"
)

func newBoardCmd(app *App) *cobra.Command {
	var mine, all, useTUI bool
	cmd := &cobra.Command{
		Use:   "board [project]",
		Short: "Show open tasks as a Kanban board (interactive TUI on TTY)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			var domain []any
			if !all {
				domain = append(domain, []any{"state", "not in", []string{"1_done", "1_canceled"}})
			}
			if len(args) == 1 {
				pid, err := ResolveID(cmd.Context(), c, "project.project", args[0], nil)
				if err != nil {
					return err
				}
				domain = append(domain, []any{"project_id", "=", pid})
			}
			if mine {
				uid, err := ResolveUser(cmd.Context(), c, "me")
				if err != nil {
					return err
				}
				domain = append(domain, []any{"user_ids", "in", []int64{uid}})
			}
			tasks, err := odoo.SearchRead[odoo.Task](cmd.Context(), c, "project.task", domain, taskFields, 0, 0, "stage_id asc, date_deadline asc, id asc")
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]any{"tasks": tasks})
			}
			if useTUI || (output.IsTTY(os.Stdout) && !app.NoInput) {
				return tui.RunBoard(tasks)
			}
			rows := make([][]string, 0, len(tasks))
			for _, t := range tasks {
				rows = append(rows, []string{strconv.FormatInt(t.ID, 10), t.StageID.Name, t.Name, string(t.State)})
			}
			output.PrintTable(os.Stdout, []string{"ID", "STAGE", "NAME", "STATE"}, rows, app.NoHeaders)
			return nil
		},
	}
	cmd.Flags().BoolVar(&mine, "mine", false, "Only tasks assigned to me")
	cmd.Flags().BoolVar(&all, "all", false, "Include finished tasks")
	cmd.Flags().BoolVar(&useTUI, "tui", false, "Force interactive Bubble Tea board")
	return cmd
}
