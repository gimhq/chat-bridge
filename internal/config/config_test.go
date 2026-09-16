package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var envKeys = []string{"CHATBRIDGE_CONFIG", "CHATBRIDGE_SERVER_TOKEN", "CHATBRIDGE_SERVER_TOKEN_FILE", "CHATBRIDGE_SERVER_ADDR",
	"CHATBRIDGE_LOG_LEVEL", "CHATBRIDGE_STORAGE_DATA_DIR", "CHATBRIDGE_MEDIA_AUTO_DOWNLOAD", "CHATBRIDGE_MEDIA_AUTO_DOWNLOAD_MAX_MB",
	"CHATBRIDGE_MEDIA_MAX_UPLOAD_MB", "CHATBRIDGE_EVENTS_RETENTION_DAYS", "CHATBRIDGE_ADAPTERS_TELEGRAM_API_ID", "CHATBRIDGE_ADAPTERS_TELEGRAM_API_HASH",
	"CHATBRIDGE_ADAPTERS_TELEGRAM_BRIDGEV2", "CHATBRIDGE_ROOT_DIR", "LODE_DIR", "CHATBRIDGE_LOG_FILE", "CHATBRIDGE_LOG_MAX_SIZE_MB",
	"CHATBRIDGE_LOG_MAX_FILES"}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range envKeys {
		t.Setenv(k, "")
	}
	t.Chdir(t.TempDir()) // no stray ./chat-bridge.yaml
}

func TestLoadEnvOnly(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
		check   func(Config) bool
	}{
		{
			name: "defaults with token",
			env:  map[string]string{"CHATBRIDGE_SERVER_TOKEN": "0123456789abcdef"},
			check: func(c Config) bool {
				return c.Server.Addr == ":8080" && filepath.IsAbs(c.Storage.DataDir) && strings.HasSuffix(c.Storage.DataDir, "data") &&
					c.Log.Level == "info" && c.Media.MaxUploadMB == 64 && len(c.Media.AutoDownload) == 3 &&
					c.Media.AutoDownloadMaxMB == 16 && c.Events.RetentionDays == 7 && c.Events.PressTimeoutS == 10 && c.Source == ""
			},
		},
		{
			name: "overrides",
			env: map[string]string{
				"CHATBRIDGE_SERVER_TOKEN": "0123456789abcdef", "CHATBRIDGE_SERVER_ADDR": ":9000", "CHATBRIDGE_LOG_LEVEL": "debug",
				"CHATBRIDGE_MEDIA_MAX_UPLOAD_MB": "8", "CHATBRIDGE_MEDIA_AUTO_DOWNLOAD": " image , file", "CHATBRIDGE_STORAGE_DATA_DIR": "/var/lib/cb",
				"CHATBRIDGE_EVENTS_PRESS_TIMEOUT_S": "3",
			},
			check: func(c Config) bool {
				return c.Server.Addr == ":9000" && c.Log.Level == "debug" && c.Media.MaxUploadMB == 8 &&
					len(c.Media.AutoDownload) == 2 && c.Media.AutoDownload[1] == "file" && c.Storage.DataDir == "/var/lib/cb" && c.Events.PressTimeoutS == 3
			},
		},
		{name: "bad press timeout", env: map[string]string{"CHATBRIDGE_SERVER_TOKEN": "0123456789abcdef", "CHATBRIDGE_EVENTS_PRESS_TIMEOUT_S": "0"}, wantErr: "invalid config"},
		{name: "missing token", env: map[string]string{}, wantErr: "server.token"},
		{name: "short token", env: map[string]string{"CHATBRIDGE_SERVER_TOKEN": "short"}, wantErr: "server.token"},
		{name: "bad log level", env: map[string]string{"CHATBRIDGE_SERVER_TOKEN": "0123456789abcdef", "CHATBRIDGE_LOG_LEVEL": "loud"}, wantErr: "invalid config"},
		{name: "bad retention", env: map[string]string{"CHATBRIDGE_SERVER_TOKEN": "0123456789abcdef", "CHATBRIDGE_EVENTS_RETENTION_DAYS": "0"}, wantErr: "invalid config"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			cfg, err := Load("", "")
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("want error containing %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !tt.check(cfg) {
				t.Fatalf("unexpected config %+v", cfg)
			}
		})
	}
}

func TestLoadFileAndPrecedence(t *testing.T) {
	clearEnv(t)
	dir := t.TempDir()
	tokenFile := filepath.Join(dir, "token")
	if err := os.WriteFile(tokenFile, []byte("file-token-0123456789\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "cb.yaml")
	if err := os.WriteFile(path, []byte(`
server:
  addr: ":9001"
  token_file: `+tokenFile+`
storage:
  data_dir: `+filepath.Join(dir, "state")+`
media:
  auto_download: [image]
  max_upload_mb: 32
log:
  level: warn
`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path, "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Token != "file-token-0123456789" || cfg.Server.Addr != ":9001" || cfg.Log.Level != "warn" ||
		cfg.Media.MaxUploadMB != 32 || len(cfg.Media.AutoDownload) != 1 || cfg.Source != path {
		t.Fatalf("file config: %+v", cfg)
	}
	if cfg.Events.RetentionDays != 7 {
		t.Fatalf("default not kept under file: %d", cfg.Events.RetentionDays)
	}
	// Environment overrides the file.
	t.Setenv("CHATBRIDGE_LOG_LEVEL", "error")
	t.Setenv("CHATBRIDGE_MEDIA_AUTO_DOWNLOAD", "image,video")
	cfg, err = Load(path, "")
	if err != nil || cfg.Log.Level != "error" || len(cfg.Media.AutoDownload) != 2 {
		t.Fatalf("env precedence: %+v %v", cfg, err)
	}
	// CHATBRIDGE_CONFIG selects the file when no path is given; a missing explicit file is an error.
	t.Setenv("CHATBRIDGE_CONFIG", path)
	if cfg, err = Load("", ""); err != nil || cfg.Source != path {
		t.Fatalf("env config path: %v %s", err, cfg.Source)
	}
	if _, err := Load(filepath.Join(dir, "nope.yaml"), ""); err == nil {
		t.Fatal("missing explicit file accepted")
	}
	// Without a root setting the working directory is the root: its chat-bridge.yaml is picked up.
	t.Setenv("CHATBRIDGE_CONFIG", "")
	wd := t.TempDir()
	t.Chdir(wd)
	if err := os.WriteFile(filepath.Join(wd, defaultFile), []byte("server:\n  token: cwd-token-0123456789\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load("", "")
	if err != nil || cfg.Server.Token != "cwd-token-0123456789" || cfg.Storage.DataDir != filepath.Join(wd, "data") {
		t.Fatalf("cwd default file: %+v %v", cfg, err)
	}
	if err := os.WriteFile(filepath.Join(wd, defaultFile), []byte("server: [broken\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load("", ""); err == nil {
		t.Fatal("broken yaml accepted")
	}
}

func TestAdapterDefaults(t *testing.T) {
	clearEnv(t)
	t.Setenv("CHATBRIDGE_SERVER_TOKEN", "0123456789abcdef")
	cfg, err := Load("", "")
	if err != nil || cfg.Adapters.Telegram.APIID != 0 || cfg.Adapters.Telegram.APIHash != "" || cfg.Adapters.Telegram.Bridgev2 {
		t.Fatalf("defaults: %+v %v", cfg.Adapters, err)
	}
	// Third-level keys map as CHATBRIDGE_ADAPTERS_<PLATFORM>_<KEY>.
	t.Setenv("CHATBRIDGE_ADAPTERS_TELEGRAM_API_ID", "12345")
	t.Setenv("CHATBRIDGE_ADAPTERS_TELEGRAM_API_HASH", "deadbeef")
	t.Setenv("CHATBRIDGE_ADAPTERS_TELEGRAM_BRIDGEV2", "true")
	cfg, err = Load("", "")
	if err != nil || cfg.Adapters.Telegram.APIID != 12345 || cfg.Adapters.Telegram.APIHash != "deadbeef" || !cfg.Adapters.Telegram.Bridgev2 {
		t.Fatalf("env: %+v %v", cfg.Adapters, err)
	}
	// File form.
	dir := t.TempDir()
	path := filepath.Join(dir, "cb.yaml")
	if err := os.WriteFile(path, []byte("server:\n  token: file-token-0123456789\nadapters:\n  telegram:\n    api_id: 777\n    api_hash: h\n    bridgev2: true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CHATBRIDGE_ADAPTERS_TELEGRAM_API_ID", "")
	t.Setenv("CHATBRIDGE_ADAPTERS_TELEGRAM_API_HASH", "")
	t.Setenv("CHATBRIDGE_ADAPTERS_TELEGRAM_BRIDGEV2", "")
	cfg, err = Load(path, "")
	if err != nil || cfg.Adapters.Telegram.APIID != 777 || cfg.Adapters.Telegram.APIHash != "h" || !cfg.Adapters.Telegram.Bridgev2 {
		t.Fatalf("file: %+v %v", cfg.Adapters, err)
	}
}

func TestPersonsAutoLinkSetting(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("CHATBRIDGE_CONFIG", "")
	t.Setenv("CHATBRIDGE_SERVER_TOKEN", "0123456789abcdef-token")
	cfg, err := Load("", "")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Persons.AutoLinkByPhone {
		t.Fatal("auto-link by phone must default to on")
	}
	t.Setenv("CHATBRIDGE_PERSONS_AUTO_LINK_BY_PHONE", "false")
	if cfg, err = Load("", ""); err != nil {
		t.Fatal(err)
	}
	if cfg.Persons.AutoLinkByPhone {
		t.Fatal("CHATBRIDGE_PERSONS_AUTO_LINK_BY_PHONE=false must turn it off")
	}
}

func TestRootDir(t *testing.T) {
	clearEnv(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, defaultFile), []byte("server:\n  token: root-token-0123456789\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	check := func(name string, cfg Config, err error) {
		t.Helper()
		if err != nil || cfg.RootDir != root || cfg.Source != filepath.Join(root, defaultFile) || cfg.Server.Token != "root-token-0123456789" ||
			cfg.Storage.DataDir != filepath.Join(root, "data") || cfg.Log.File != filepath.Join(root, "data", "logs", "chat-bridge.log") ||
			cfg.DBPath() != filepath.Join(root, "data", "db", "chatbridge.db") || cfg.MediaDir() != filepath.Join(root, "data", "media") ||
			cfg.TempDir() != filepath.Join(root, "data", "tmp") || cfg.Log.MaxSizeMB != 20 || cfg.Log.MaxFiles != 5 {
			t.Fatalf("%s: %+v %v", name, cfg, err)
		}
	}
	cfg, err := Load("", root)
	check("flag", cfg, err)
	t.Setenv("LODE_DIR", root)
	cfg, err = Load("", "")
	check("lode dir", cfg, err)
	t.Setenv("CHATBRIDGE_ROOT_DIR", root)
	t.Setenv("LODE_DIR", t.TempDir())
	cfg, err = Load("", "")
	check("env beats lode dir", cfg, err)
	if cfg, err = Load("", t.TempDir()); err == nil && cfg.RootDir == root {
		t.Fatal("flag must beat the environment")
	}

	// Relative data_dir and log.file anchor on the root and data dir; absolute ones stay; off disables the file.
	t.Setenv("CHATBRIDGE_STORAGE_DATA_DIR", "state")
	t.Setenv("CHATBRIDGE_LOG_FILE", "/var/log/cb.log")
	if cfg, err = Load("", root); err != nil || cfg.Storage.DataDir != filepath.Join(root, "state") || cfg.Log.File != "/var/log/cb.log" {
		t.Fatalf("anchoring: %+v %v", cfg, err)
	}
	t.Setenv("CHATBRIDGE_STORAGE_DATA_DIR", "/srv/elsewhere")
	t.Setenv("CHATBRIDGE_LOG_FILE", "off")
	if cfg, err = Load("", root); err != nil || cfg.Storage.DataDir != "/srv/elsewhere" || cfg.Log.File != "" {
		t.Fatalf("absolute data dir, log off: %+v %v", cfg, err)
	}
	t.Setenv("CHATBRIDGE_LOG_FILE", "")
	t.Setenv("CHATBRIDGE_LOG_MAX_FILES", "0")
	if _, err = Load("", root); err == nil {
		t.Fatal("log.max_files 0 accepted")
	}
}
