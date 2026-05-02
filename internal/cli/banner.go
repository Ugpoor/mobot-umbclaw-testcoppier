package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/openclaw/mobot/internal/i18n"
)

const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
	ColorGray1 = "\033[90m"
	ColorGray2 = "\033[37m"
	ColorGray3 = "\033[2m"
)

var LOBSTER_ASCII = []string{
	"░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░",
	"▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄▄",
	"███████░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░███████",
	"█████░░░░░░░░██▀▀▀▀▀▀██░░░░░░░░██▀▀▀▀▀▀██░░░░░░░░█████",
	"███░░░░░░░░░░██▄▄▄▄▄▄██░░░░░░░░██▄▄▄▄▄▄██░░░░░░░░░░███",
	"██████░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░██████",
	"████████░░░░░░░░░░░░░░░░░███████░░░░░░░░░░░░░░████████",
	"                     🦹  mobot  🦹                   ",
	" ",
}

func IsTerminal() bool {
	fileInfo, _ := os.Stdout.Stat()
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}

func FormatBanner(version string, lang string) string {
	var builder strings.Builder
	
	appName := i18n.GetText("commands.appName", lang)
	if appName == "commands.appName" || appName == "" {
		if lang == "zh" {
			appName = "魔博"
		} else {
			appName = "mobot"
		}
	}
	
	titleText := i18n.GetText("commands.titleText", lang)
	if titleText == "commands.titleText" || titleText == "" {
		if lang == "zh" {
			titleText = "魔博"
		} else {
			titleText = "mobot"
		}
	}

	if IsTerminal() {
		foregroundColor := ColorGreen
		
		for _, line := range LOBSTER_ASCII {
			if strings.Contains(line, "mobot") {
				builder.WriteString(ColorGray1 + "              " + ColorCyan + "🦹" + foregroundColor + " " + appName + " " + ColorCyan + "🦹" + ColorReset + "\n")
			} else {
				coloredLine := ""
				for _, ch := range line {
					switch ch {
					case '█', '▄', '▀':
						coloredLine += foregroundColor + string(ch)
					case '░':
						coloredLine += ColorGray1 + string(ch)
					default:
						coloredLine += ColorWhite + string(ch)
					}
				}
				builder.WriteString(coloredLine + ColorReset + "\n")
			}
		}
	} else {
		for _, line := range LOBSTER_ASCII {
			if strings.Contains(line, "mobot") {
				builder.WriteString("                     🦹  " + appName + "  🦹                   \n")
			} else {
				builder.WriteString(line + "\n")
			}
		}
	}
	
	if IsTerminal() {
		builder.WriteString(ColorGreen + titleText + " " + ColorReset + version + "\n\n")
	} else {
		builder.WriteString(titleText + " " + version + "\n\n")
	}
	
	return builder.String()
}

func PrintBanner(version string, lang string) {
	fmt.Print(FormatBanner(version, lang))
}

func PrintBannerDefault(version string) {
	PrintBanner(version, i18n.GetLanguage())
}