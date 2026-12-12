package main

import (
	"os"
	"testing"
	"time"

	"github.com/pterm/pterm"
)

func TestStatusFitsOneRow(t *testing.T) {
	text := dbProgressText("DB 2-3/4 local", 107<<20, 100<<20, 25*time.Second, 10*time.Second)
	assertStringEqual(t, "progress", statusText(text, 80), "DB 2-3/4 local: sent 100.0 MiB, read 107.0 MiB, 25s, idle 10s")
	assertStringEqual(t, "narrow terminal", statusText(text, 32), "DB 2-3/4 local: sent 100.0 MiB,")
	assertStringEqual(t, "wide characters", statusText("DB 界界", 7), "DB 界")
	assertStringEqual(t, "control characters", statusText("db\n\r\t\x1bname", 40), "db    name")
}

func TestStatusSkipsDisabledAndRedirectedOutput(t *testing.T) {
	if startStatus("disabled") {
		t.Fatal("live output started with pterm disabled")
	}
	t.Setenv("TERM", "xterm")
	log, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	original := os.Stdout
	os.Stdout = log
	defer func() { os.Stdout = original }()
	pterm.EnableOutput()
	defer pterm.DisableOutput()
	if startStatus("redirected") {
		t.Fatal("live output started in a log file")
	}
}
