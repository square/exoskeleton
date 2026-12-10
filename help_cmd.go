package exoskeleton

import (
	"fmt"
	"regexp"

	"github.com/square/exit"
)

// HelpHelp is the help text for the built-in 'help' command.
const HelpHelp = `USAGE
   %[1]s help [<command>]

OPTIONS
   -a, --all   Expand submodules and display all subcommands

EXAMPLES
   Display the documentation for the 'foobar' command
   $ %[1]s help foobar

   Expand modules and display a menu of all commands available
   $ %[1]s --all`

// HelpExec implements the 'help' command.
func HelpExec(e *Entrypoint, args, _ []string) error {
	if cmd, rest, err := e.Identify(args); err != nil {
		return err
	} else if IsNull(cmd) {
		return exit.ErrUnknownSubcommand
	} else if help, err := e.helpFor(cmd, rest); err != nil {
		return err
	} else {
		printHelp(help)
		return nil
	}
}

func (e *Entrypoint) helpFor(cmd Command, args []string) (string, error) {
	if subcmds, err := cmd.Subcommands(); err != nil {
		return "", err
	} else if len(subcmds) > 0 {
		return e.buildModuleHelp(cmd, args)
	} else {
		return cmd.Help()
	}
}

func (e *Entrypoint) printModuleHelp(cmd Command, args []string) error {
	help, err := e.buildModuleHelp(cmd, args)
	printHelp(help)
	return err
}

func (e *Entrypoint) buildModuleHelp(cmd Command, args []string) (string, error) {
	// If `Subcommands()` will return an error, return early
	if _, err := cmd.Subcommands(); err != nil {
		return "", err
	}

	opts, _ := ParseMenuArgs(args)
	opts.HeadingFor = e.menuHeadingFor
	opts.Template = e.menuTemplate

	menu, errs := MenuFor(cmd, &opts)
	for _, err := range errs {
		e.onError(err)
	}
	return menu, nil
}

// ParseMenuArgs reads the flags a module's menu accepts (-a, --all; see
// HelpHelp) from args. It returns the MenuOptions those flags select and the
// arguments it did not consume, in their original order. Parsing stops at
// "--": it and every argument after it are returned in rest.
//
// Only Depth is set in the returned MenuOptions; callers that build a menu
// from it must set HeadingFor, SummaryFor and Template themselves.
func ParseMenuArgs(args []string) (opts MenuOptions, rest []string) {
	for i, arg := range args {
		switch arg {
		case "--":
			return opts, append(rest, args[i:]...)
		case "-a", "--all":
			opts.Depth = -1
		default:
			rest = append(rest, arg)
		}
	}
	return opts, rest
}

func printHelp(help string) {
	fmt.Println(formatHelp(help))
	fmt.Println()
}

func formatHelp(help string) string {
	re := regexp.MustCompile(`(?m)^([A-Z ]+)$`)
	return string(re.ReplaceAll([]byte(help), []byte("\033[1m$1\033[0m")))
}
