package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func supervised(t *testing.T, state map[string]any) string {
	t.Helper()
	dir := t.TempDir()
	b, _ := json.Marshal(state)
	if err := os.WriteFile(filepath.Join(dir, "state.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LODE_DIR", dir)
	t.Setenv("LODE_INSTANCE", "99-test")
	return dir
}

func TestSupervisorEndpoints(t *testing.T) {
	dir := supervised(t, map[string]any{"current": "1.0.0", "last_good": "0.9.0", "available": "1.1.0", "status": "running"})
	e := newEnv(t)

	rec, out := e.do("GET", "/v1/supervisor", nil)
	if rec.Code != 200 || out["supervised"] != true || out["current"] != "1.0.0" || out["has_update"] != true {
		t.Fatalf("status: %d %v", rec.Code, out)
	}
	if rec, out = e.do("POST", "/v1/supervisor/upgrade", map[string]any{"version": "1.1.0"}); rec.Code != 202 {
		t.Fatalf("upgrade: %d %v", rec.Code, out)
	}
	if rec, out = e.do("POST", "/v1/supervisor/rollback", nil); rec.Code != 202 {
		t.Fatalf("rollback: %d %v", rec.Code, out)
	}
	if rec, out = e.do("POST", "/v1/supervisor/restart", nil); rec.Code != 202 {
		t.Fatalf("restart: %d %v", rec.Code, out)
	}
	b, err := os.ReadFile(filepath.Join(dir, "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	var state map[string]any
	if err := json.Unmarshal(b, &state); err != nil {
		t.Fatal(err)
	}
	if state["target"] != "0.9.0" || state["restart_nonce"] != float64(1) {
		t.Fatalf("requests written: %v", state)
	}
}

func TestSupervisorEndpointsWithoutLode(t *testing.T) {
	t.Setenv("LODE_DIR", "")
	e := newEnv(t)
	if rec, out := e.do("GET", "/v1/supervisor", nil); rec.Code != 200 || out["supervised"] != false {
		t.Fatalf("status: %d %v", rec.Code, out)
	}
	for _, path := range []string{"/v1/supervisor/upgrade", "/v1/supervisor/rollback", "/v1/supervisor/restart"} {
		if rec, out := e.do("POST", path, nil); rec.Code != 422 {
			t.Fatalf("%s outside lode: %d %v", path, rec.Code, out)
		}
	}
}
