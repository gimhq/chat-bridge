package core

import (
	"context"
	"encoding/json"
	"time"

	"gimhq/chat-bridge/internal/lode"
	"gimhq/chat-bridge/internal/model"
	"gimhq/chat-bridge/internal/store"
)

// supervisorPoll is how often the watcher re-reads lode's state (lode itself polls about once a
// second, so this only bounds how fast the API learns about a change).
const supervisorPoll = 2 * time.Second

// supervisor returns a client for the lode instance running this process.
func (c *Core) supervisor() (*lode.Client, error) {
	if !lode.IsSupervised() {
		return nil, errUnsupported("supervisor")
	}
	cl, err := lode.FromEnv()
	if err != nil {
		return nil, errUnsupported("supervisor")
	}
	return cl, nil
}

// SupervisorStatus reports what lode knows about this deployment. Outside lode only Supervised
// and Version are set.
func (c *Core) SupervisorStatus() model.SupervisorStatus {
	out := model.SupervisorStatus{Supervised: lode.IsSupervised(), Version: c.version, History: []model.SupervisorRelease{}}
	cl, err := c.supervisor()
	if err != nil {
		return out
	}
	st, err := cl.Read()
	if err != nil {
		out.LastError = err.Error()
		return out
	}
	if st == nil {
		return out
	}
	out.Status, out.Current, out.LastGood, out.Available = string(st.Status), st.Current, st.LastGood, st.Available
	out.Target, out.Channel, out.Hold, out.LastCheck = st.Target, st.Channel, st.Hold, st.LastCheck
	if st.LastError != "" {
		out.LastError = st.LastError
	}
	if out.Current == "" {
		out.Current = lode.ActiveVersion()
	}
	out.HasUpdate = out.Available != "" && out.Available != out.Current
	for _, h := range st.History {
		out.History = append(out.History, model.SupervisorRelease{Version: h.Version, At: h.At, Result: h.Result})
	}
	return out
}

// SupervisorUpgrade asks lode to install a version ("" means the newest one). lode downloads,
// verifies and installs it, then restarts this process.
func (c *Core) SupervisorUpgrade(version string) (model.SupervisorStatus, error) {
	cl, err := c.supervisor()
	if err != nil {
		return model.SupervisorStatus{}, err
	}
	if version == "" {
		version = "latest"
	}
	if err := cl.RequestUpdate(version); err != nil {
		return model.SupervisorStatus{}, errInvalid("%v", err)
	}
	c.log.Info("supervisor upgrade requested", "version", version)
	return c.emitSupervisor(true), nil
}

// SupervisorRollback asks lode to go back to a version, or to the last one it recorded as good.
func (c *Core) SupervisorRollback(version string) (model.SupervisorStatus, error) {
	cl, err := c.supervisor()
	if err != nil {
		return model.SupervisorStatus{}, err
	}
	target, err := cl.Rollback(version)
	if err != nil {
		return model.SupervisorStatus{}, errConflict("no version to roll back to: " + err.Error())
	}
	c.log.Info("supervisor rollback requested", "version", target)
	return c.emitSupervisor(true), nil
}

// SupervisorRestart asks lode to stop this process and launch the same version again.
func (c *Core) SupervisorRestart() (model.SupervisorStatus, error) {
	cl, err := c.supervisor()
	if err != nil {
		return model.SupervisorStatus{}, err
	}
	nonce, err := cl.Reboot()
	if err != nil {
		return model.SupervisorStatus{}, errInvalid("%v", err)
	}
	c.log.Info("supervisor restart requested", "nonce", nonce)
	return c.emitSupervisor(true), nil
}

// SupervisorReady tells lode this version can serve traffic, which is what
// `[supervise].readiness = "state"` waits for. A no-op outside lode.
func (c *Core) SupervisorReady() {
	cl, err := c.supervisor()
	if err != nil {
		return
	}
	if err := cl.MarkReady(); err != nil {
		c.log.Warn("report ready to lode", "err", err)
		return
	}
	c.log.Info("reported ready to lode", "version", lode.ActiveVersion())
}

// emitSupervisor reports the current supervisor state as an event. The watcher only emits on a
// change; a request always does, because lode stops this process seconds later (a restart changes
// no reported field at all) and the client would otherwise see nothing.
func (c *Core) emitSupervisor(force bool) model.SupervisorStatus {
	st := c.SupervisorStatus()
	cur, _ := json.Marshal(st)
	c.supMu.Lock()
	changed := string(cur) != c.supLast
	c.supLast = string(cur)
	c.supMu.Unlock()
	if !changed && !force {
		return st
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := c.tx(ctx, func(tx *store.Store) error { return emit(ctx, tx, "", model.EvSupervisorState, st) }); err != nil {
		c.log.Warn("emit supervisor state", "err", err)
	}
	return st
}

// watchSupervisor emits supervisor.updated whenever lode's state changes (a new version is
// advertised, an update starts, a rollback lands), so clients can follow it live.
func (c *Core) watchSupervisor() {
	defer c.wg.Done()
	if !lode.IsSupervised() {
		return
	}
	ticker := time.NewTicker(supervisorPoll)
	defer ticker.Stop()
	first, _ := json.Marshal(c.SupervisorStatus())
	c.supMu.Lock()
	c.supLast = string(first)
	c.supMu.Unlock()
	for {
		select {
		case <-c.stopCh:
			return
		case <-ticker.C:
			c.emitSupervisor(false)
		}
	}
}
