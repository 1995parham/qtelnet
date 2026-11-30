package main

import (
	"github.com/1995parham/qtelnet/internal/cmd"
	"github.com/pterm/pterm"
	"github.com/pterm/pterm/putils"
)

func main() {
	header, err := pterm.DefaultBigText.WithLetters(
		putils.LettersFromStringWithStyle("q", pterm.NewStyle(pterm.FgCyan)),
		putils.LettersFromStringWithStyle("Tel", pterm.NewStyle(pterm.FgLightMagenta)),
		putils.LettersFromStringWithStyle("Net", pterm.NewStyle(pterm.FgLightRed)),
	).Srender()
	if err != nil {
		_ = err
	}

	pterm.DefaultCenter.Println(header)

	cmd.Execute()
}
