package cli

import (
	"github.com/openclaw/mobot/internal/i18n"
	"github.com/urfave/cli/v2"
)

func T(name string) string {
	return i18n.GetText(name, i18n.GetLanguage())
}

func Tf(name string, args ...interface{}) string {
	return i18n.GetText(name, i18n.GetLanguage(), args...)
}

func CmdName(name string) string {
	translated := i18n.GetText("cmd_" + name, i18n.GetLanguage())
	if translated == "cmd_"+name {
		return name
	}
	return translated
}

func CmdUsage(usage string) string {
	translated := i18n.GetText("usage_" + usage, i18n.GetLanguage())
	if translated == "usage_"+usage {
		return usage
	}
	return translated
}

func Command(name, usage string, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   CmdName(name),
		Usage:  CmdUsage(usage),
		Action: action,
	}
}

func CommandWithSubcommands(name, usage string, subcommands []*cli.Command) *cli.Command {
	return &cli.Command{
		Name:        CmdName(name),
		Usage:       CmdUsage(usage),
		Subcommands: subcommands,
	}
}

func CommandWithFlags(name, usage string, flags []cli.Flag, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   CmdName(name),
		Usage:  CmdUsage(usage),
		Flags:  flags,
		Action: action,
	}
}

func CommandWithAliases(name string, aliases []string, usage string, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:    CmdName(name),
		Aliases: aliases,
		Usage:   CmdUsage(usage),
		Action:  action,
	}
}
