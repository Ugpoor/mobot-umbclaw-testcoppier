package cli

import (
	"github.com/openclaw/mobot/internal/i18n"
	"github.com/urfave/cli/v2"
)

func I18nCmdName(key string) string {
	return key
}

func I18nCmdUsage(key string) string {
	lang := i18n.GetLanguage()
	t := i18n.GetText("commands.usage_"+key, lang)
	if t != "commands.usage_"+key && t != "" {
		return t
	}
	return key
}

func I18nFlagUsage(key string) string {
	lang := i18n.GetLanguage()
	t := i18n.GetText("flags."+key, lang)
	if t != "flags."+key && t != "" {
		return t
	}
	return key
}

func BuildCommand(name, usage string, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   name,
		Usage:  I18nCmdUsage(usage),
		Action: action,
	}
}

func BuildCommandWithAliases(name string, aliases []string, usage string, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:    name,
		Aliases: aliases,
		Usage:   I18nCmdUsage(usage),
		Action:  action,
	}
}

func BuildCommandWithSubcommands(name, usage string, subcommands []*cli.Command) *cli.Command {
	return &cli.Command{
		Name:        name,
		Usage:       I18nCmdUsage(usage),
		Subcommands: subcommands,
	}
}

func BuildCommandWithFlags(name, usage string, flags []cli.Flag, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   name,
		Usage:  I18nCmdUsage(usage),
		Flags:  flags,
		Action: action,
	}
}
