package log

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestNewDefaultsToJSON(t *testing.T) {
	var buf bytes.Buffer
	logger, err := New(Options{Writer: &buf})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	logger.Info("honk", "goose", "honkifer")

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, buf.String())
	}
	if entry["msg"] != "honk" || entry["level"] != "info" || entry["goose"] != "honkifer" {
		t.Errorf("entry = %#v, want msg=honk level=info goose=honkifer", entry)
	}
	if _, ok := entry["time"]; !ok {
		t.Error("entry has no timestamp")
	}
}

func TestLevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	logger, err := New(Options{Writer: &buf})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	logger.Debug("quiet")
	if buf.Len() != 0 {
		t.Errorf("debug logged at default info level: %s", buf.String())
	}
	logger.Warn("loud")
	if !strings.Contains(buf.String(), "loud") {
		t.Errorf("warn not logged: %s", buf.String())
	}
}

func TestDebugLevel(t *testing.T) {
	var buf bytes.Buffer
	logger, err := New(Options{Writer: &buf, Level: "debug"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	logger.Debug("visible")
	if !strings.Contains(buf.String(), "visible") {
		t.Errorf("debug not logged at debug level: %s", buf.String())
	}
}

func TestFormats(t *testing.T) {
	for _, format := range []string{"json", "text", "logfmt"} {
		t.Run(format, func(t *testing.T) {
			var buf bytes.Buffer
			logger, err := New(Options{Writer: &buf, Format: format})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			logger.Info("honk")
			if !strings.Contains(buf.String(), "honk") {
				t.Errorf("message missing in %s output: %s", format, buf.String())
			}
		})
	}
}

func TestInvalidOptions(t *testing.T) {
	if _, err := New(Options{Level: "loud"}); err == nil {
		t.Error("New accepted invalid level")
	}
	if _, err := New(Options{Format: "yaml"}); err == nil {
		t.Error("New accepted invalid format")
	}
}
