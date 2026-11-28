package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/hanzxtf/hodoo/internal/odoo"
	"github.com/hanzxtf/hodoo/internal/output"
	"github.com/spf13/cobra"
)

// App holds global CLI state and flags.
type App struct {
	URL       string
	APIKey    string
	DB        string
	Insecure  bool
	JSON      bool
	Output    string
	NoHeaders bool
	DryRun    bool
	Force     bool
	NoInput   bool
	Quiet     bool
}

func (a *App) mode() output.Mode {
	return output.DetectMode(a.JSON, a.Output)
}

func (a *App) client(requireKey bool) (*odoo.Client, error) {
	cfg, warn := odoo.ResolveConfig(a.URL, a.APIKey, a.DB)
	cfg.InsecureCert = a.Insecure
	if warn != "" && !a.Quiet {
		fmt.Fprintln(os.Stderr, warn)
	}
	if requireKey && cfg.APIKey == "" {
		return nil, &odoo.Error{
			Kind:    odoo.KindConfig,
			Message: "no API key: pass --api-key or set ODOO_API_KEY",
		}
	}
	return odoo.NewClient(cfg)
}

func (a *App) confirmDelete(summary string) error {
	if a.Force {
		return nil
	}
	if a.NoInput || !output.IsTTY(os.Stdin) {
		return &odoo.Error{
			Kind:    odoo.KindConfig,
			Message: fmt.Sprintf("refusing to delete without -f/--force in non-interactive mode (%s)", summary),
		}
	}
	var confirmed bool
	err := huh.NewConfirm().
		Title(fmt.Sprintf("Delete %s?", summary)).
		Affirmative("Yes, delete").
		Negative("Cancel").
		Value(&confirmed).
		Run()
	if err != nil {
		return err
	}
	if !confirmed {
		return &odoo.Error{Kind: odoo.KindConfig, Message: "aborted"}
	}
	return nil
}

func readTextOrStdin(val string) (string, error) {
	if val != "-" {
		return val, nil
	}
	b, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(b), "\n"), nil
}

// NewRootCmd builds the Cobra command tree.
func NewRootCmd() *cobra.Command {
	app := &App{}
	root := &cobra.Command{
		Use:           "hodoo",
		Short:         "Odoo 19 JSON-2 CLI",
		Version:       fullVersion(),
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	pf := root.PersistentFlags()
	pf.StringVar(&app.URL, "url", "", "Odoo server URL (ODOO_URL)")
	pf.StringVar(&app.APIKey, "api-key", "", "Odoo API key (ODOO_API_KEY)")
	pf.StringVar(&app.DB, "db", "", "Odoo database name (ODOO_DB)")
	pf.BoolVar(&app.Insecure, "insecure", false, "Accept invalid TLS certificates")
	pf.BoolVar(&app.JSON, "json", false, "Output JSON")
	pf.StringVarP(&app.Output, "output", "o", "", "Output format: table|json")
	pf.BoolVar(&app.NoHeaders, "no-headers", false, "Omit table headers")
	pf.BoolVarP(&app.DryRun, "dry-run", "n", false, "Print mutation payload without sending")
	pf.BoolVarP(&app.Force, "force", "f", false, "Skip delete confirmation")
	pf.BoolVar(&app.NoInput, "no-input", false, "Never prompt; fail instead")
	pf.BoolVarP(&app.Quiet, "quiet", "q", false, "Suppress warnings and confirmations on stderr")

	root.AddCommand(
		newSelfVersionCmd(app),
		newVersionCmd(app),
		newWhoamiCmd(app),
		newConfigCmd(app),
		newCallCmd(app),
		newProjectCmd(app),
		newTaskCmd(app),
		newMilestoneCmd(app),
		newTagCmd(app),
		newBoardCmd(app),
		newCompletionsCmd(root),
	)
	return root
}

// Execute runs the CLI and returns the process exit code (0, 1, or 2).
func Execute() int {
	root := NewRootCmd()
	if err := root.Execute(); err != nil {
		oe, ok := odoo.AsError(err)
		if !ok {
			oe = &odoo.Error{Kind: odoo.KindConfig, Message: err.Error()}
		}
		_ = output.PrintJSON(os.Stderr, oe)
		if oe.Kind == odoo.KindConfig {
			return 2
		}
		return 1
	}
	return 0
}
