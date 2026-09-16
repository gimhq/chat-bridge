// Package model holds the JSON types shared by the API, the core, and adapters.
// Shapes follow docs/api.md.
package model

import (
	"encoding/json"
	"time"
)

// Account status values.
const (
	StatusUnpaired     = "unpaired"
	StatusLoggingIn    = "logging_in"
	StatusConnecting   = "connecting"
	StatusConnected    = "connected"
	StatusDisconnected = "disconnected"
	StatusError        = "error"
)

// Error is the {code, message} pair used on accounts and login steps.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Account is one logged-in identity on one platform.
type Account struct {
	ID           string          `json:"id"`
	Platform     string          `json:"platform"`
	Adapter      string          `json:"adapter"`
	Status       string          `json:"status"`
	Self         *Contact        `json:"self"`
	Login        *LoginRecord    `json:"login,omitempty"`
	Capabilities []string        `json:"capabilities"`
	Config       json.RawMessage `json:"config,omitempty"`
	Device       json.RawMessage `json:"device,omitempty"`
	Stats        *AccountStats   `json:"stats,omitempty"`
	Error        *Error          `json:"error"`
	CreatedAt    time.Time       `json:"created_at"`
	ConnectedAt  *time.Time      `json:"connected_at"`
}

// LoginRecord remembers how a session was established.
type LoginRecord struct {
	Flow       string    `json:"flow"`
	Identifier string    `json:"identifier,omitempty"`
	At         time.Time `json:"at"`
}

// AccountStats are derived counts shown on GET /accounts/{a}.
type AccountStats struct {
	Chats           int64      `json:"chats"`
	Messages        int64      `json:"messages"`
	RequestsPending int64      `json:"requests_pending"`
	LastInboundAt   *time.Time `json:"last_inbound_at"`
	LastEventID     string     `json:"last_event_id"`
}

// Names splits the several names a platform can have for one user.
type Names struct {
	Alias       string `json:"alias,omitempty"`
	AliasSource string `json:"alias_source,omitempty"`
	Profile     string `json:"profile,omitempty"`
	Username    string `json:"username,omitempty"`
	First       string `json:"first,omitempty"`
	Last        string `json:"last,omitempty"`
}

// Contact is a user as seen by one account.
type Contact struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Names     Names           `json:"names"`
	Handle    string          `json:"handle,omitempty"`
	Phone     string          `json:"phone,omitempty"`
	Email     string          `json:"email,omitempty"`
	Avatar    *AvatarRef      `json:"avatar"`
	Bio       string          `json:"bio,omitempty"`
	IsSelf    bool            `json:"is_self"`
	IsContact bool            `json:"is_contact"`
	Blocked   bool            `json:"blocked"`
	PersonID  string          `json:"person_id,omitempty"`
	UpdatedAt time.Time       `json:"updated_at"`
	Raw       json.RawMessage `json:"raw,omitempty"`
}

// AvatarRef points at a stored avatar image.
type AvatarRef struct {
	MediaID string `json:"media_id"`
}

// Chat kinds.
const (
	ChatDirect  = "direct"
	ChatGroup   = "group"
	ChatChannel = "channel"
	ChatSelf    = "self"
)

// Chat is a conversation.
type Chat struct {
	ID               string          `json:"id"`
	AccountID        string          `json:"account_id"`
	Kind             string          `json:"kind"`
	Name             string          `json:"name,omitempty"`
	Avatar           *AvatarRef      `json:"avatar"`
	UnreadCount      int64           `json:"unread_count"`
	LastMessageAt    *time.Time      `json:"last_message_at"`
	LastMessage      *Message        `json:"last_message,omitempty"`
	Muted            bool            `json:"muted"`
	Archived         bool            `json:"archived"`
	Tags             []string        `json:"tags"`
	PinnedMessageIDs []string        `json:"pinned_message_ids"`
	EphemeralTTL     *int64          `json:"ephemeral_ttl_s"`
	PersonID         string          `json:"person_id,omitempty"`
	Participants     []Participant   `json:"participants,omitempty"`
	Raw              json.RawMessage `json:"raw,omitempty"`
	UpdatedAt        time.Time       `json:"-"`
}

// Participant is a chat member.
type Participant struct {
	ID       string `json:"id"`
	Name     string `json:"name,omitempty"`
	ChatName string `json:"chat_name,omitempty"`
	Role     string `json:"role"`
}

// Sender identifies the author of a message.
type Sender struct {
	ID       string `json:"id"`
	Name     string `json:"name,omitempty"`
	ChatName string `json:"chat_name,omitempty"`
	PersonID string `json:"person_id,omitempty"`
}

// Outbound message status values.
const (
	MsgPending   = "pending"
	MsgSent      = "sent"
	MsgDelivered = "delivered"
	MsgRead      = "read"
	MsgFailed    = "failed"
)

// Message is one chat message.
type Message struct {
	ID        string          `json:"id"`
	AccountID string          `json:"account_id"`
	ChatID    string          `json:"chat_id"`
	Sender    Sender          `json:"sender"`
	FromMe    bool            `json:"from_me"`
	Timestamp time.Time       `json:"timestamp"`
	Content   Content         `json:"content"`
	ReplyTo   string          `json:"reply_to,omitempty"`
	ThreadID  string          `json:"thread_id,omitempty"`
	Mentions  []string        `json:"mentions"`
	Forwarded bool            `json:"forwarded"`
	Ephemeral *Ephemeral      `json:"ephemeral"`
	EditedAt  *time.Time      `json:"edited_at"`
	DeletedAt *time.Time      `json:"deleted_at"`
	Reactions []Reaction      `json:"reactions"`
	Status    string          `json:"status,omitempty"`
	ClientID  string          `json:"client_id,omitempty"`
	Raw       json.RawMessage `json:"raw,omitempty"`
}

// Ephemeral marks disappearing or view-once messages.
type Ephemeral struct {
	ExpiresAt time.Time `json:"expires_at"`
	ViewOnce  bool      `json:"view_once"`
}

// Reaction is one emoji from one sender.
type Reaction struct {
	Emoji    string `json:"emoji"`
	SenderID string `json:"sender_id"`
}

// Content types.
const (
	ContentText        = "text"
	ContentImage       = "image"
	ContentVideo       = "video"
	ContentAudio       = "audio"
	ContentVoice       = "voice"
	ContentFile        = "file"
	ContentSticker     = "sticker"
	ContentLocation    = "location"
	ContentContact     = "contact"
	ContentPoll        = "poll"
	ContentCall        = "call"
	ContentPayment     = "payment"
	ContentSystem      = "system"
	ContentDeleted     = "deleted"
	ContentExpired     = "expired"
	ContentUnsupported = "unsupported"
)

// Content is the body of a message; exactly one Type applies.
type Content struct {
	Type        string        `json:"type"`
	Text        string        `json:"text,omitempty"`
	Format      string        `json:"format,omitempty"`
	Attachments []Attachment  `json:"attachments,omitempty"`
	Location    *Location     `json:"location,omitempty"`
	Contacts    []ContactCard `json:"contacts,omitempty"`
	Poll        *Poll         `json:"poll,omitempty"`
	Call        *Call         `json:"call,omitempty"`
	System      *System       `json:"system,omitempty"`
	Unsupported *Unsupported  `json:"unsupported,omitempty"`
	// Buttons are inline buttons under the message, in rows.
	Buttons [][]Button `json:"buttons,omitempty"`
}

// Button is one inline button: Data is delivered back on press, URL is opened by the client.
type Button struct {
	Text string `json:"text"`
	Data string `json:"data,omitempty"`
	URL  string `json:"url,omitempty"`
}

// Attachment states.
const (
	MediaReady   = "ready"
	MediaPending = "pending"
	MediaFailed  = "failed"
	MediaRemote  = "remote"
	MediaPurged  = "purged"
)

// Attachment describes a media item.
type Attachment struct {
	MediaID          string          `json:"media_id"`
	Mime             string          `json:"mime"`
	Size             int64           `json:"size,omitempty"`
	FileName         string          `json:"file_name,omitempty"`
	Width            int             `json:"width,omitempty"`
	Height           int             `json:"height,omitempty"`
	DurationMs       int64           `json:"duration_ms,omitempty"`
	SHA256           string          `json:"sha256,omitempty"`
	URL              string          `json:"url,omitempty"`
	ThumbnailMediaID string          `json:"thumbnail_media_id,omitempty"`
	State            string          `json:"state"`
	RemoteRef        json.RawMessage `json:"-"`
}

// Location content.
type Location struct {
	Lat       float64    `json:"lat"`
	Lon       float64    `json:"lon"`
	Name      string     `json:"name,omitempty"`
	Address   string     `json:"address,omitempty"`
	LiveUntil *time.Time `json:"live_until,omitempty"`
}

// ContactCard content.
type ContactCard struct {
	Name   string   `json:"name"`
	Phones []string `json:"phones,omitempty"`
	Emails []string `json:"emails,omitempty"`
	VCard  string   `json:"vcard,omitempty"`
}

// Poll content.
type Poll struct {
	Question string       `json:"question"`
	Options  []PollOption `json:"options"`
	Multi    bool         `json:"multi"`
	Closed   bool         `json:"closed"`
}

// PollOption is one poll answer.
type PollOption struct {
	Text  string `json:"text"`
	Votes int    `json:"votes"`
}

// Call content.
type Call struct {
	Kind      string `json:"kind"`
	State     string `json:"state"`
	DurationS int64  `json:"duration_s,omitempty"`
}

// System content: platform-generated timeline notices.
type System struct {
	Kind    string   `json:"kind"`
	Actor   string   `json:"actor,omitempty"`
	Targets []string `json:"targets,omitempty"`
	Value   string   `json:"value,omitempty"`
}

// Unsupported content names the platform type the adapter could not map.
type Unsupported struct {
	PlatformType string `json:"platform_type"`
}

// EditRequest is the body of PATCH /accounts/{a}/messages/{msg}. Nil leaves a part unchanged;
// an empty Buttons removes the keyboard.
type EditRequest struct {
	Content *Content    `json:"content,omitempty"`
	Buttons *[][]Button `json:"buttons,omitempty"`
}

// ButtonPress is the data of a message.button event.
type ButtonPress struct {
	ChatID    string    `json:"chat_id"`
	MessageID string    `json:"message_id"`
	UserID    string    `json:"user_id"`
	Sender    Sender    `json:"sender"`
	Data      string    `json:"data"`
	PressID   string    `json:"press_id"`
	PressedAt time.Time `json:"pressed_at"`
}

// PressAnswer is the body of POST /accounts/{a}/presses/{press}/answer.
type PressAnswer struct {
	Text  string `json:"text,omitempty"`
	Alert bool   `json:"alert,omitempty"`
}

// SendRequest is the body of POST /chats/{chat}/messages.
type SendRequest struct {
	ClientID string   `json:"client_id,omitempty"`
	Content  Content  `json:"content"`
	ReplyTo  string   `json:"reply_to,omitempty"`
	ThreadID string   `json:"thread_id,omitempty"`
	Mentions []string `json:"mentions,omitempty"`
}

// Login step kinds.
const (
	StepInput   = "input"
	StepDisplay = "display"
	StepDone    = "done"
	StepFailed  = "failed"
)

// LoginStep is one state of the login machine.
type LoginStep struct {
	Flow    string        `json:"flow"`
	Step    string        `json:"step"`
	Input   *LoginInput   `json:"input,omitempty"`
	Display *LoginDisplay `json:"display,omitempty"`
	Self    *Contact      `json:"self,omitempty"`
	Error   *Error        `json:"error,omitempty"`
}

// LoginInput asks the owner for fields.
type LoginInput struct {
	Fields []LoginField `json:"fields"`
}

// LoginField describes one input.
type LoginField struct {
	Name    string `json:"name"`
	Type    string `json:"type"`
	Label   string `json:"label,omitempty"`
	Pattern string `json:"pattern,omitempty"`
}

// LoginDisplay shows the owner something (QR, code, URL).
type LoginDisplay struct {
	Type      string     `json:"type"`
	Data      string     `json:"data"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// LoginFlow is one way an adapter can log in.
type LoginFlow struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Platform is what GET /platforms returns.
type Platform struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	Capabilities []string           `json:"capabilities"`
	LoginFlows   []LoginFlow        `json:"login_flows"`
	ConfigSchema json.RawMessage    `json:"config_schema,omitempty"`
	Instances    []PlatformInstance `json:"instances"`
}

// PlatformInstance is one connected adapter of a platform.
type PlatformInstance struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Version      string   `json:"version,omitempty"`
	Remote       bool     `json:"remote"`
	Capabilities []string `json:"capabilities"`
}

// Event types.
const (
	EvMessageNew      = "message.new"
	EvMessageUpdated  = "message.updated"
	EvMessageDeleted  = "message.deleted"
	EvMessageReaction = "message.reaction"
	EvMessageReceipt  = "message.receipt"
	EvMessageButton   = "message.button"
	EvChatNew         = "chat.new"
	EvChatUpdated     = "chat.updated"
	EvChatTyping      = "chat.typing"
	EvPresence        = "presence"
	EvContactUpdated  = "contact.updated"
	EvAccountStatus   = "account.status"
	EvLoginStep       = "account.login_step"
	EvPlatform        = "platform.event"
	EvRequestNew      = "request.new"
	EvRequestUpdated  = "request.updated"
	EvPersonUpdated   = "person.updated"
	EvSupervisorState = "supervisor.updated"
)

// Event is the envelope on /events and webhooks.
type Event struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	AccountID string          `json:"account_id,omitempty"`
	Timestamp time.Time       `json:"timestamp"`
	Data      json.RawMessage `json:"data"`
}

// Webhook is a consumer subscription.
type Webhook struct {
	ID        string     `json:"id"`
	URL       string     `json:"url"`
	Secret    string     `json:"-"`
	AccountID string     `json:"account_id,omitempty"`
	Types     []string   `json:"types,omitempty"`
	Cursor    string     `json:"cursor"`
	Failures  int        `json:"failures"`
	PausedAt  *time.Time `json:"paused_at"`
	CreatedAt time.Time  `json:"created_at"`
}

// KeyStatus is the E2EE identity of an account (GET /accounts/{a}/keys).
type KeyStatus struct {
	DeviceID    string `json:"device_id"`
	Fingerprint string `json:"fingerprint"`
	CrossSigned bool   `json:"cross_signed"`
	Backup      struct {
		Version string `json:"version,omitempty"`
		Enabled bool   `json:"enabled"`
	} `json:"backup"`
	Sessions int `json:"sessions"`
}

// KeyVerifyResult is the outcome of POST /accounts/{a}/keys/verify.
type KeyVerifyResult struct {
	CrossSigned      bool   `json:"cross_signed"`
	BackupVersion    string `json:"backup_version,omitempty"`
	SessionsImported int    `json:"sessions_imported"`
}

// Request kinds (api.md §4.8).
const (
	RequestKindContact    = "contact_request"
	RequestKindChatInvite = "chat_invite"
	RequestKindJoin       = "join_request"
	RequestKindCall       = "call"
)

// Request states.
const (
	RequestPending  = "pending"
	RequestAccepted = "accepted"
	RequestRejected = "rejected"
	RequestExpired  = "expired"
	// RequestIgnored closes a request in the bridge only; the platform is never told.
	RequestIgnored = "ignored"
)

// Request answers.
const (
	ActionAccept = "accept"
	ActionReject = "reject"
	ActionIgnore = "ignore"
)

// Request is something the platform waits on the owner to answer: an invite, a join request, a call.
type Request struct {
	ID         string          `json:"id"`
	AccountID  string          `json:"account_id"`
	Kind       string          `json:"kind"`
	State      string          `json:"state"`
	From       *Sender         `json:"from"`
	Chat       *RequestChat    `json:"chat"`
	Message    string          `json:"message,omitempty"`
	Call       *CallInfo       `json:"call,omitempty"`
	Actions    []string        `json:"actions"`
	CreatedAt  time.Time       `json:"created_at"`
	ExpiresAt  *time.Time      `json:"expires_at"`
	AnsweredAt *time.Time      `json:"answered_at"`
	Raw        json.RawMessage `json:"raw,omitempty"`
}

// RequestChat names the chat a request is about.
type RequestChat struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
	Kind string `json:"kind,omitempty"`
}

// CallInfo describes an incoming call request.
type CallInfo struct {
	Kind string `json:"kind"` // voice|video
}

// FillActions sets the answers a client should offer. Calls are only ignored: rejecting one from
// the bridge hangs up on every device of the account, so it is not offered (the reject endpoint
// still works for callers that want exactly that). Answered requests offer nothing.
func (r *Request) FillActions() {
	switch {
	case r.State != RequestPending:
		r.Actions = []string{}
	case r.Kind == RequestKindCall:
		r.Actions = []string{ActionIgnore}
	default:
		r.Actions = []string{ActionAccept, ActionReject, ActionIgnore}
	}
}

// Person link sources.
const (
	LinkManual = "manual"
	LinkPhone  = "phone"
)

// Person is a bridge-local identity grouping one human's contacts across accounts (api.md §3.8).
// It never reaches a platform and never changes routing.
type Person struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Tags      []string        `json:"tags"`
	Notes     string          `json:"notes"`
	Links     []PersonLink    `json:"links"`
	Channels  []PersonChannel `json:"channels"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// PersonLink is one contact that belongs to a person; name, handle, phone and platform describe
// the contact as the account sees it.
type PersonLink struct {
	AccountID string    `json:"account_id"`
	UserID    string    `json:"user_id"`
	Platform  string    `json:"platform,omitempty"`
	Name      string    `json:"name,omitempty"`
	Handle    string    `json:"handle,omitempty"`
	Phone     string    `json:"phone,omitempty"`
	Source    string    `json:"source"`
	LinkedAt  time.Time `json:"linked_at"`
}

// PersonChannel is the direct chat with a linked contact, for choosing where to reply.
type PersonChannel struct {
	AccountID     string     `json:"account_id"`
	UserID        string     `json:"user_id"`
	ChatID        string     `json:"chat_id"`
	Name          string     `json:"name,omitempty"`
	LastMessageAt *time.Time `json:"last_message_at"`
}

// PersonSuggestion groups unlinked contacts on different accounts that look like one human.
type PersonSuggestion struct {
	Contacts []PersonLink `json:"contacts"`
	Reason   string       `json:"reason"`
}

// ResolvedChat is the result of chat.resolve.
type ResolvedChat struct {
	ChatID string `json:"chat_id"`
	Kind   string `json:"kind"`
	UserID string `json:"user_id,omitempty"`
}

// Token is an API token limited to a scope (api.md §4.11). The admin token from the configuration
// is not a Token. Secret is only set in the answer to the request that created the token.
type Token struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Scope      TokenScope `json:"scope"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	Secret     string     `json:"token,omitempty"`
}

// TokenScope is the allowlist of a token: the listed persons with every contact linked to them,
// the listed contacts with their direct chats, and the listed chats. ReadOnly takes away every
// action that reaches the platform (send, edit, delete, react, typing, read receipts, uploads,
// starting a chat).
type TokenScope struct {
	Persons  []string       `json:"persons"`
	Contacts []TokenContact `json:"contacts"`
	Chats    []TokenChat    `json:"chats"`
	ReadOnly bool           `json:"read_only"`
}

// TokenContact names a contact in a token scope.
type TokenContact struct {
	AccountID string `json:"account_id"`
	UserID    string `json:"user_id"`
}

// TokenChat names a chat in a token scope.
type TokenChat struct {
	AccountID string `json:"account_id"`
	ChatID    string `json:"chat_id"`
}

// SupervisorRelease is one entry of the supervisor's rollout history.
type SupervisorRelease struct {
	Version string `json:"version"`
	At      string `json:"at,omitempty"`
	Result  string `json:"result,omitempty"` // good | bad
}

// SupervisorStatus is what the lode supervisor reports about this deployment (api.md §4.14).
// Supervised is false when the bridge runs on its own; the rest is then empty.
type SupervisorStatus struct {
	Supervised bool                `json:"supervised"`
	Version    string              `json:"version"`
	Status     string              `json:"status,omitempty"`
	Current    string              `json:"current,omitempty"`
	LastGood   string              `json:"last_good,omitempty"`
	Available  string              `json:"available,omitempty"`
	HasUpdate  bool                `json:"has_update"`
	Target     string              `json:"target,omitempty"`
	Channel    string              `json:"channel,omitempty"`
	Hold       bool                `json:"hold"`
	LastCheck  string              `json:"last_check,omitempty"`
	LastError  string              `json:"last_error,omitempty"`
	History    []SupervisorRelease `json:"history"`
}
