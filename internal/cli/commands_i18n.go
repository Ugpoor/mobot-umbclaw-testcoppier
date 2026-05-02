package cli

import (
	"github.com/openclaw/mobot/internal/i18n"
	"github.com/urfave/cli/v2"
)

func GetCmdName(key string) string {
	lang := i18n.GetLanguage()
	t := i18n.GetText("cmd_"+key, lang)
	if t == "cmd_"+key {
		return key
	}
	return t
}

func GetCmdUsage(key string) string {
	lang := i18n.GetLanguage()
	t := i18n.GetText("usage_"+key, lang)
	if t == "usage_"+key {
		return key
	}
	return t
}

func NewCommand(name, usage string, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   GetCmdName(name),
		Usage:  GetCmdUsage(usage),
		Action: action,
	}
}

func NewCommandWithAliases(name string, aliases []string, usage string, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:    GetCmdName(name),
		Aliases: aliases,
		Usage:   GetCmdUsage(usage),
		Action:  action,
	}
}

func NewCommandWithSubcommands(name, usage string, subcommands []*cli.Command) *cli.Command {
	return &cli.Command{
		Name:        GetCmdName(name),
		Usage:       GetCmdUsage(usage),
		Subcommands: subcommands,
	}
}

func NewCommandWithFlags(name, usage string, flags []cli.Flag, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   GetCmdName(name),
		Usage:  GetCmdUsage(usage),
		Flags:  flags,
		Action: action,
	}
}
