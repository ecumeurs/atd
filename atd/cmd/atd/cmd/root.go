package cmd

import (
	"errors"
	"fmt"
	"os"
	"runtime/debug"
	"atd-tools/pkg/workspace"
	"github.com/spf13/cobra"
)

var Verbose bool
var Project string

var rootCmd = &cobra.Command{
	Use:     "atd",
	Short:   "Atomic Traceable Documentation toolkit",
	Version: GetVersion(),
	Long: fmt.Sprintf(`atd is the unified CLI for managing Atomic Traceable Documentation.
It provides subcommands for checking atoms and their links,
indexing codebases, searching semantically, and more.

Configuration is loaded from the .atd file found at the project root.

Revision: %s`, GetVersion()),
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if printsHelp(cmd) || replacesConfig(cmd) {
			return nil
		}
		_, err := workspace.Load(".", Project)
		if err != nil {
			quiet(cmd)
		}
		return err
	},
}

func GetVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	revision := ""
	modified := false
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" {
			revision = setting.Value
		}
		if setting.Key == "vcs.modified" {
			modified = setting.Value == "true"
		}
	}
	if revision == "" {
		return "unknown"
	}
	if modified {
		revision += "*"
	}
	return revision
}

// ExitError is an error that carries the process exit status to use. A
// command returns one when its outcome is not a plain failure (status 1):
// findings were reported (2) or there was nothing to check (3).
type ExitError struct {
	Code int
	Msg  string
}

func (e *ExitError) Error() string { return e.Msg }

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		var ee *ExitError
		if errors.As(err, &ee) {
			if ee.Msg != "" {
				fmt.Fprintln(os.Stderr, ee.Msg)
			}
			os.Exit(ee.Code)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// showHelp is what a command that only groups others runs. Running something
// is what makes cobra apply Args, which refuses a word that is no subcommand.
func showHelp(cmd *cobra.Command, _ []string) error { return cmd.Help() }

// printsHelp reports whether a command only prints help: one that runs showHelp,
// or cobra's own.
func printsHelp(cmd *cobra.Command) bool {
	return cmd == configCmd || cmd == workspaceCmd || (cmd.Name() == "help" && cmd.Parent() == cmd.Root())
}

// quiet makes a command report an error once, without cobra's own "Error:"
// line and usage dump in front of it: the message is the whole answer.
func quiet(c *cobra.Command) {
	c.SilenceUsage = true
	c.SilenceErrors = true
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&Verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().StringVarP(&Project, "project", "p", "", "active project name")
}
