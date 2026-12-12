package main

import (
	"io"
	"os"
	"strings"
	"unicode"

	"github.com/mattn/go-runewidth"
	"github.com/pterm/pterm"
	"golang.org/x/term"
)

// Only a terminal can replace a transient line. Logs get final results only.
type liveStatus bool

const clearLine = "\r\x1b[2K"

func startStatus(text string) liveStatus {
	active := liveStatus(pterm.Output && os.Getenv("TERM") != "dumb" && term.IsTerminal(int(os.Stdout.Fd())))
	active.update(text)
	return active
}

func (active liveStatus) update(text string) {
	if !active {
		return
	}
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err == nil && width > 1 {
		_, _ = io.WriteString(os.Stdout, clearLine+statusText(text, width))
	}
}

func statusText(text string, width int) string {
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, text)
	// Leave the last column empty to avoid terminal auto-wrap.
	return runewidth.Truncate(text, width-1, "")
}

func (active liveStatus) clear() {
	if active {
		_, _ = io.WriteString(os.Stdout, clearLine)
	}
}

func (active liveStatus) success(message string) {
	active.clear()
	pterm.Success.Println(message)
}

func (active liveStatus) fail(message string) {
	active.clear()
	pterm.Error.Println(message)
}
