// Package logging builds the process logger: JSON lines on stdout and, when a file is configured,
// in a size-rotated log file as well.
package logging

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"slices"
	"strings"

	"gopkg.in/natefinch/lumberjack.v2"
)

// Options configure New.
type Options struct {
	Level     string // debug | info | warn | error; anything else is info
	File      string // absolute path; empty logs to stdout only
	MaxSizeMB int    // rotate when the file reaches this size
	MaxFiles  int    // rotated files kept, compressed
	Stdout    io.Writer
}

// New returns the logger and a function that closes the log file.
func New(o Options) (*slog.Logger, func() error) {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(o.Level)); err != nil {
		lvl = slog.LevelInfo
	}
	w := o.Stdout
	if w == nil {
		w = os.Stdout
	}
	closeFile := func() error { return nil }
	if o.File != "" {
		file := &lumberjack.Logger{Filename: o.File, MaxSize: o.MaxSizeMB, MaxBackups: o.MaxFiles, Compress: true}
		w, closeFile = fileFirst{file: file, stdout: w}, file.Close
	}
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: lvl})), closeFile
}

// fileFirst writes each line to the log file, then to stdout. Unlike io.MultiWriter a failing
// stdout (a closed pipe) never costs the file its lines.
type fileFirst struct{ file, stdout io.Writer }

func (w fileFirst) Write(p []byte) (int, error) {
	n, err := w.file.Write(p)
	_, _ = w.stdout.Write(p)
	return n, err
}

// ZerologWriter feeds JSON lines from a zerolog logger (mautrix libraries) into l, so they reach the
// same outputs as the rest of the process.
func ZerologWriter(l *slog.Logger) io.Writer { return zerologWriter{l} }

type zerologWriter struct{ l *slog.Logger }

func (w zerologWriter) Write(p []byte) (int, error) {
	var rec map[string]any
	if err := json.Unmarshal(p, &rec); err != nil {
		w.l.Info(strings.TrimSpace(string(p)))
		return len(p), nil
	}
	msg, _ := rec["message"].(string)
	lvl := slog.LevelInfo
	switch rec["level"] {
	case "trace", "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error", "fatal", "panic":
		lvl = slog.LevelError
	}
	delete(rec, "message")
	delete(rec, "level")
	delete(rec, "time")
	keys := make([]string, 0, len(rec))
	for k := range rec {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	attrs := make([]any, 0, 2*len(keys))
	for _, k := range keys {
		attrs = append(attrs, k, rec[k])
	}
	w.l.Log(context.Background(), lvl, msg, attrs...)
	return len(p), nil
}
