package main

import (
	"fmt"
	"os"

	"github.com/openclaw/mobot/internal/cli"
	"github.com/openclaw/mobot/internal/i18n"
	cliv2 "github.com/urfave/cli/v2"
)

func main() {
	cli.PrintBannerDefault("1.0.0")

	if err := cli.InitServices(); err != nil {
		fmt.Printf("Failed to initialize services: %v\n", err)
		os.Exit(1)
	}

	lang := i18n.GetLanguage()
	appName := i18n.GetText("appName", lang)
	if appName == "appName" {
		appName = "mobot"
	}
	appUsage := i18n.GetText("appUsage", lang)
	if appUsage == "appUsage" {
		appUsage = "mobot Intelligent Assistant"
	}

	helpName := i18n.GetText("helpName", lang)
	if helpName == "helpName" || helpName == "" {
		helpName = "mobot"
	}

	app := &cliv2.App{
		Name:              appName,
		HelpName:          helpName,
		Usage:             appUsage,
		Version:           "1.0.0",
		Commands:          cli.GetCommands(),
		HideHelpCommand:   true,
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Println(err)
	}
}
