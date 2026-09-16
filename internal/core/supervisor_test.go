package core

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gimhq/chat-bridge/internal/model"
	"gimhq/chat-bridge/internal/store"
)

// lodeDir fakes a supervised process: a state.json in a temp dir plus the env lode injects.
func lodeDir(t *testing.T, state map[string]any) string {
	t.Helper()
	dir := t.TempDir()
	writeState(t, dir, state)
	t.Setenv("LODE_DIR", dir)
	t.Setenv("LODE_INSTANCE", "1234-test")
	t.Setenv("LODE_ACTIVE_VERSION", "1.0.0")
	return dir
}

func writeState(t *testing.T, dir string, state map[string]any) {
	t.Helper()
	b, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "state.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func readState(t *testing.T, dir string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestSupervisorWithoutLode(t *testing.T) {
	t.Setenv("LODE_DIR", "")
	c, _ := newCore(t)
	st := c.SupervisorStatus()
	if st.Supervised || st.Version != "v-test" || len(st.History) != 0 {
		t.Fatalf("status: %+v", st)
	}
	for name, err := range map[string]error{
		"upgrade":  errOf(c.SupervisorUpgrade("")),
		"rollback": errOf(c.SupervisorRollback("")),
		"restart":  errOf(c.SupervisorRestart()),
	} {
		if AsError(err).Status != http.StatusUnprocessableEntity {
			t.Fatalf("%s outside lode: %v", name, err)
		}
	}
	c.SupervisorReady() // must not panic
}

func TestSupervisorStatusAndRequests(t *testing.T) {
	dir := lodeDir(t, map[string]any{
		"current": "1.0.0", "last_good": "0.9.0", "available": "1.1.0", "channel": "stable",
		"status": "running", "last_check": "2026-09-16T00:00:00Z",
		"history": []map[string]string{{"version": "1.0.0", "at": "2026-09-15T00:00:00Z", "result": "good"}},
	})
	c, _ := newCore(t)

	st := c.SupervisorStatus()
	if !st.Supervised || st.Current != "1.0.0" || st.LastGood != "0.9.0" || st.Available != "1.1.0" || !st.HasUpdate ||
		st.Status != "running" || st.Channel != "stable" || st.Version != "v-test" || len(st.History) != 1 || st.History[0].Result != "good" {
		t.Fatalf("status: %+v", st)
	}

	if _, err := c.SupervisorUpgrade(""); err != nil {
		t.Fatal(err)
	}
	if got := readState(t, dir)["target"]; got != "latest" {
		t.Fatalf("upgrade target: %v", got)
	}
	if _, err := c.SupervisorUpgrade("1.1.0"); err != nil {
		t.Fatal(err)
	}
	if got := readState(t, dir)["target"]; got != "1.1.0" {
		t.Fatalf("pinned upgrade target: %v", got)
	}
	if _, err := c.SupervisorRollback(""); err != nil {
		t.Fatal(err)
	}
	if got := readState(t, dir)["target"]; got != "0.9.0" {
		t.Fatalf("rollback target: %v", got)
	}
	if _, err := c.SupervisorRestart(); err != nil {
		t.Fatal(err)
	}
	// A request is reported right away: lode stops this process before the watcher would notice.
	evs, err := c.st.ListEvents(context.Background(), 0, store.EventFilter{Types: []string{model.EvSupervisorState}}, 10)
	if err != nil || len(evs) == 0 {
		t.Fatalf("supervisor events: %d %v", len(evs), err)
	}
	if got := readState(t, dir)["restart_nonce"]; got != float64(1) {
		t.Fatalf("restart nonce: %v", got)
	}
	// lode's own fields survive the writes.
	if got := readState(t, dir)["current"]; got != "1.0.0" {
		t.Fatalf("lode fields overwritten: %v", got)
	}
	c.SupervisorReady()
	if got := readState(t, dir)["ready"]; got != "1234-test" {
		t.Fatalf("ready: %v", got)
	}
}

func TestSupervisorRollbackWithoutLastGood(t *testing.T) {
	lodeDir(t, map[string]any{"current": "1.0.0", "status": "running"})
	c, _ := newCore(t)
	if err := errOf(c.SupervisorRollback("")); AsError(err).Status != http.StatusConflict {
		t.Fatalf("rollback without last_good: %v", err)
	}
}

func TestSupervisorWatchEmitsUpdates(t *testing.T) {
	dir := lodeDir(t, map[string]any{"current": "1.0.0", "status": "running"})
	c, _ := newCore(t) // Start launches the watcher
	// Keep changing lode's state: the watcher only emits on a change, and its first snapshot may
	// already include an early write.
	n := 0
	eventually(t, func() bool {
		n++
		writeState(t, dir, map[string]any{"current": "1.0.0", "status": "updating", "available": fmt.Sprintf("1.1.%d", n)})
		evs, err := c.st.ListEvents(context.Background(), 0, store.EventFilter{Types: []string{model.EvSupervisorState}}, 10)
		if err != nil || len(evs) == 0 {
			return false
		}
		return strings.Contains(string(evs[len(evs)-1].Data), `"status":"updating"`)
	})
}

func errOf[T any](_ T, err error) error { return err }
