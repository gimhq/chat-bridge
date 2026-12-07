package logging

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"
)

func TestStdoutAndRotatedFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "logs", "chat-bridge.log")
	var stdout bytes.Buffer
	log, closeFile := New(Options{Level: "info", File: file, MaxSizeMB: 1, MaxFiles: 2, Stdout: &stdout})
	log.Debug("hidden")
	log.Info("hello", "k", "v")
	if !strings.Contains(stdout.String(), `"msg":"hello"`) || strings.Contains(stdout.String(), "hidden") {
		t.Fatalf("stdout: %s", stdout.String())
	}
	if b, err := os.ReadFile(file); err != nil || !strings.Contains(string(b), `"k":"v"`) {
		t.Fatalf("file: %s %v", b, err)
	}

	// Past MaxSizeMB the file rotates into a compressed backup; at most MaxFiles are kept.
	line := strings.Repeat("x", 4096)
	for range 3 * 260 {
		log.Info(line)
	}
	if err := closeFile(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		// lumberjack compresses in the background, also after Close; wait until no plain backup is
		// left so it does not race the temp dir cleanup.
		plain, _ := filepath.Glob(filepath.Join(dir, "logs", "chat-bridge-*.log"))
		backups, _ := filepath.Glob(filepath.Join(dir, "logs", "chat-bridge-*.log.gz"))
		if len(plain) == 0 && len(backups) >= 1 && len(backups) <= 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("rotated backups: %v", backups)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

type brokenPipe struct{}

func (brokenPipe) Write([]byte) (int, error) { return 0, os.ErrClosed }

func TestFileSurvivesBrokenStdout(t *testing.T) {
	file := filepath.Join(t.TempDir(), "cb.log")
	log, closeFile := New(Options{Level: "info", File: file, MaxSizeMB: 1, MaxFiles: 1, Stdout: brokenPipe{}})
	log.Info("shutting down")
	_ = closeFile()
	if b, err := os.ReadFile(file); err != nil || !strings.Contains(string(b), "shutting down") {
		t.Fatalf("file after stdout failure: %q %v", b, err)
	}
}

func TestStdoutOnly(t *testing.T) {
	var stdout bytes.Buffer
	log, closeFile := New(Options{Level: "bogus", Stdout: &stdout})
	log.Info("x")
	if err := closeFile(); err != nil || !strings.Contains(stdout.String(), `"level":"INFO"`) {
		t.Fatalf("stdout only: %q %v", stdout.String(), err)
	}
}

func TestZerologWriter(t *testing.T) {
	var out bytes.Buffer
	log, _ := New(Options{Level: "debug", Stdout: &out})
	zl := zerolog.New(ZerologWriter(log.With("adapter", "signal"))).With().Str("account", "sig1").Logger()
	zl.Warn().Int("attempt", 2).Msg("reconnecting")
	var rec map[string]any
	if err := json.Unmarshal(out.Bytes(), &rec); err != nil {
		t.Fatalf("%s: %v", out.String(), err)
	}
	if rec["level"] != "WARN" || rec["msg"] != "reconnecting" || rec["adapter"] != "signal" || rec["account"] != "sig1" || rec["attempt"] != float64(2) {
		t.Fatalf("record: %v", rec)
	}
}
