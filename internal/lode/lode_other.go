//go:build !unix

// Package lode: platforms without flock (Windows) never run under lode, so the SDK surface the
// bridge uses reports "not supervised" and every request fails.
package lode

import (
	"errors"
	"time"
)

// Status is the lifecycle status lode reports (kebab-case on the wire).
type Status string

// Lifecycle statuses.
const (
	StatusStarting    Status = "starting"
	StatusRunning     Status = "running"
	StatusHeld        Status = "held"
	StatusUpdating    Status = "updating"
	StatusRollingBack Status = "rolling-back"
	StatusStopping    Status = "stopping"
	StatusStopped     Status = "stopped"
	StatusError       Status = "error"
)

// HistoryEntry is one entry in lode's rollout history.
type HistoryEntry struct {
	Version string `json:"version"`
	At      string `json:"at"`
	Result  string `json:"result"`
}

// State is the parsed state.json.
type State struct {
	Current          string         `json:"current,omitempty"`
	LastGood         string         `json:"last_good,omitempty"`
	Available        string         `json:"available,omitempty"`
	Channel          string         `json:"channel,omitempty"`
	Status           Status         `json:"status,omitempty"`
	PID              int            `json:"pid,omitempty"`
	LastCheck        string         `json:"last_check,omitempty"`
	LastError        string         `json:"last_error,omitempty"`
	History          []HistoryEntry `json:"history,omitempty"`
	ConfigGeneration uint64         `json:"config_generation,omitempty"`
	Target           string         `json:"target,omitempty"`
	RestartNonce     uint64         `json:"restart_nonce,omitempty"`
	Hold             bool           `json:"hold,omitempty"`
	Ready            string         `json:"ready,omitempty"`
}

var errUnsupported = errors.New("lode: the supervisor runs on Unix only")

// Client is a handle on one lode data directory.
type Client struct{ lodeDir, instance string }

// New returns a Client for an explicit data dir and instance id.
func New(lodeDir, instance string) *Client { return &Client{lodeDir: lodeDir, instance: instance} }

// FromEnv always fails here: lode does not supervise this platform.
func FromEnv() (*Client, error) { return nil, errUnsupported }

// LodeDir reports lode's directory this Client targets.
func (c *Client) LodeDir() string { return c.lodeDir }

// Instance reports this launch's unique id.
func (c *Client) Instance() string { return c.instance }

// Read never finds a state file here.
func (c *Client) Read() (*State, error) { return nil, nil }

// Update fails: there is no supervisor to talk to.
func (c *Client) Update(func(map[string]any)) (*State, error) { return nil, errUnsupported }

// Reboot fails: there is no supervisor to talk to.
func (c *Client) Reboot() (uint64, error) { return 0, errUnsupported }

// ReloadConfig fails: there is no supervisor to talk to.
func (c *Client) ReloadConfig() (uint64, error) { return 0, errUnsupported }

// RequestUpdate fails: there is no supervisor to talk to.
func (c *Client) RequestUpdate(string) error { return errUnsupported }

// Rollback fails: there is no supervisor to talk to.
func (c *Client) Rollback(string) (string, error) { return "", errUnsupported }

// MarkReady fails: there is no supervisor to talk to.
func (c *Client) MarkReady() error { return errUnsupported }

// Handlers are the callbacks for Watch.
type Handlers struct {
	OnState func(*State)
}

// Watch returns immediately: nothing to watch.
func (c *Client) Watch(<-chan struct{}, time.Duration, Handlers) {}

// IsSupervised is always false here.
func IsSupervised() bool { return false }

// LodeDir is lode's own dir (never set here).
func LodeDir() string { return "" }

// ActiveVersion is the version lode launched (never set here).
func ActiveVersion() string { return "" }

// InstanceID is this launch's unique id (never set here).
func InstanceID() string { return "" }
