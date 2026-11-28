package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/hanzxtf/hodoo/internal/odoo"
	"github.com/hanzxtf/hodoo/internal/output"
	"github.com/spf13/cobra"
)

const appVersion = "0.2.0-go"

func newSelfVersionCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show hodoo's own version",
		RunE: func(cmd *cobra.Command, args []string) error {
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, map[string]string{"version": appVersion})
			}
			fmt.Println("hodoo", appVersion)
			return nil
		},
	}
}

func newVersionCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "odoo-version",
		Short: "Print Odoo server version (no API key required)",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(false)
			if err != nil {
				return err
			}
			v, err := c.Version(cmd.Context())
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, v)
			}
			fmt.Println(v.ServerVersion)
			return nil
		},
	}
}

func newWhoamiCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Verify URL, cert, and API key via res.users/context_get",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := app.client(true)
			if err != nil {
				return err
			}
			w, err := c.Whoami(cmd.Context())
			if err != nil {
				return err
			}
			if app.mode() == output.ModeJSON {
				return output.PrintJSON(os.Stdout, w)
			}
			fmt.Printf("uid=%d tz=%s lang=%s\n", w.UID, w.TZ, w.Lang)
			return nil
		},
	}
}

func newConfigCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage ~/.config/hodoo/env",
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "url <url>",
			Short: "Set ODOO_URL in ~/.config/hodoo/env",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := odoo.SetUserEnvKey("ODOO_URL", args[0]); err != nil {
					return err
				}
				if app.mode() == output.ModeJSON {
					return output.PrintJSON(os.Stdout, map[string]any{"key": "ODOO_URL", "ok": true})
				}
				if !app.Quiet {
					fmt.Fprintln(os.Stderr, "saved ODOO_URL")
				}
				return nil
			},
		},
		&cobra.Command{
			Use:   "api-key <key>",
			Short: "Set ODOO_API_KEY in ~/.config/hodoo/env (or - for stdin)",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				val, err := readTextOrStdin(args[0])
				if err != nil {
					return err
				}
				if err := odoo.SetUserEnvKey("ODOO_API_KEY", val); err != nil {
					return err
				}
				if app.mode() == output.ModeJSON {
					return output.PrintJSON(os.Stdout, map[string]any{"key": "ODOO_API_KEY", "ok": true})
				}
				if !app.Quiet {
					fmt.Fprintln(os.Stderr, "saved ODOO_API_KEY")
				}
				return nil
			},
		},
	)
	return cmd
}

func newCallCmd(app *App) *cobra.Command {
	var bodyStr string
	var ids []int64
	cmd := &cobra.Command{
		Use:   "call <model> <method>",
		Short: "Raw JSON-2 call escape hatch",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			raw, err := readTextOrStdin(bodyStr)
			if err != nil {
				return err
			}
			body := map[string]any{}
			if raw != "" {
				if err := json.Unmarshal([]byte(raw), &body); err != nil {
					return &odoo.Error{Kind: odoo.KindConfig, Message: "invalid --body JSON: " + err.Error()}
				}
			}
			if len(ids) > 0 {
				body["ids"] = ids
			}
			if app.DryRun {
				return output.PrintJSON(os.Stdout, map[string]any{
					"dry_run": true,
					"model":   args[0],
					"method":  args[1],
					"body":    body,
				})
			}
			c, err := app.client(true)
			if err != nil {
				return err
			}
			var resp any
			if err := c.Call(cmd.Context(), args[0], args[1], body, &resp); err != nil {
				return err
			}
			return output.PrintJSON(os.Stdout, resp)
		},
	}
	cmd.Flags().StringVar(&bodyStr, "body", "", "JSON request body (or - for stdin)")
	cmd.Flags().Int64SliceVar(&ids, "ids", nil, "Record ids (comma-separated)")
	return cmd
}
