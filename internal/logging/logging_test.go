package logging

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestParseLevel(t *testing.T) {
	cases := map[string]slog.Level{
		"":      slog.LevelInfo,
		"info":  slog.LevelInfo,
		"DEBUG": slog.LevelDebug,
		"error": slog.LevelError,
	}
	for raw, want := range cases {
		got, err := ParseLevel(raw)
		if err != nil {
			t.Fatalf("%q: %v", raw, err)
		}
		if got != want {
			t.Fatalf("%q: got %v want %v", raw, got, want)
		}
	}
	if _, err := ParseLevel("trace"); err == nil {
		t.Fatal("expected invalid level to fail")
	}
}

func TestSetupJSONIncludesLevelAndService(t *testing.T) {
	var buf bytes.Buffer
	logger, err := Setup(Options{
		Level:   "debug",
		Format:  "json",
		Service: "bikeup-api",
		Output:  &buf,
	})
	if err != nil {
		t.Fatal(err)
	}
	logger.Debug("debug message")
	logger.Info("info message")
	logger.Error("error message")

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 log lines, got %d: %s", len(lines), buf.String())
	}
	wantLevels := []string{"DEBUG", "INFO", "ERROR"}
	for i, line := range lines {
		var row map[string]any
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatal(err)
		}
		if row["level"] != wantLevels[i] {
			t.Fatalf("line %d level %v", i, row["level"])
		}
		if row["service"] != "bikeup-api" {
			t.Fatalf("missing service: %v", row)
		}
	}
}

func TestSetupHonorsInfoLevel(t *testing.T) {
	var buf bytes.Buffer
	logger, err := Setup(Options{Level: "info", Format: "json", Output: &buf})
	if err != nil {
		t.Fatal(err)
	}
	logger.Debug("hidden")
	logger.Info("visible")
	if strings.Contains(buf.String(), "hidden") {
		t.Fatalf("debug log leaked at info level: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "visible") {
		t.Fatalf("info log missing: %s", buf.String())
	}
}
