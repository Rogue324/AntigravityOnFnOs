package wechat

// BotConfig holds persistent WeChat iLink bot configuration stored in ${TRIM_PKGVAR}/wechat.json.
type BotConfig struct {
	Enabled         bool     `json:"enabled"`
	BotToken        string   `json:"bot_token"`
	AccountID       string   `json:"account_id"`
	BaseURL         string   `json:"base_url"`
	OwnerUserID     string   `json:"owner_user_id,omitempty"`
	Workspace       string   `json:"workspace,omitempty"`
	Model           string   `json:"model,omitempty"`
	Effort          string   `json:"effort,omitempty"`
	PermissionMode  string   `json:"permission_mode,omitempty"`
	RestrictToOwner bool     `json:"restrict_to_owner"`
	AllowedUsers    []string `json:"allowed_users,omitempty"`
	CreatedAt       string   `json:"created_at,omitempty"`
	ConnectedAt     string   `json:"connected_at,omitempty"`
}

// PublicBotConfig is the sanitized configuration returned to the frontend.
type PublicBotConfig struct {
	Configured      bool     `json:"configured"`
	Enabled         bool     `json:"enabled"`
	AccountID       string   `json:"account_id"`
	AccountIDMasked string   `json:"account_id_masked"`
	BaseURL         string   `json:"base_url,omitempty"`
	OwnerUserID     string   `json:"owner_user_id,omitempty"`
	Workspace       string   `json:"workspace,omitempty"`
	Model           string   `json:"model,omitempty"`
	Effort          string   `json:"effort,omitempty"`
	PermissionMode  string   `json:"permission_mode,omitempty"`
	RestrictToOwner bool     `json:"restrict_to_owner"`
	AllowedUsers    []string `json:"allowed_users"`
	CreatedAt       string   `json:"created_at,omitempty"`
	ConnectedAt     string   `json:"connected_at,omitempty"`
}

// ConfigPatch represents partial updates to BotConfig from the settings UI.
type ConfigPatch struct {
	Enabled         *bool     `json:"enabled"`
	OwnerUserID     *string   `json:"owner_user_id"`
	Workspace       *string   `json:"workspace"`
	Model           *string   `json:"model"`
	Effort          *string   `json:"effort"`
	PermissionMode  *string   `json:"permission_mode"`
	RestrictToOwner *bool     `json:"restrict_to_owner"`
	AllowedUsers    *[]string `json:"allowed_users"`
}

// BotState persists conversation-to-session mappings, long-poll cursor, and per-user context tokens.
type BotState struct {
	Conversations map[string]string `json:"conversations"`
	ContextTokens map[string]string `json:"context_tokens"`
	GetUpdatesBuf string            `json:"get_updates_buf,omitempty"`
	LastUserID    string            `json:"last_user_id,omitempty"`
}

// QRAttemptStatus describes the live state of an active or recent WeChat QR login attempt.
type QRAttemptStatus struct {
	AttemptID       string `json:"attempt_id"`
	Status          string `json:"status"` // starting | pending | scanned | connecting | connected | expired | failed | cancelled
	VerificationURL string `json:"verification_url,omitempty"`
	Error           string `json:"error,omitempty"`
	PollIntervalMs  int    `json:"poll_interval_ms"`
}

// Status describes the live runtime state of the WeChat bot service.
type Status struct {
	Config          PublicBotConfig  `json:"config"`
	ConnectionState string           `json:"connection_state"` // idle | connecting | connected | reconnecting | error
	Connected       bool             `json:"connected"`
	LastConnectedAt string           `json:"last_connected_at,omitempty"`
	LastError       string           `json:"last_error,omitempty"`
	CanSendTest     bool             `json:"can_send_test"`
	QR              *QRAttemptStatus `json:"qr,omitempty"`
	Logs            []string         `json:"logs"`
}

// InboundMessage is a normalized inbound message from WeChat iLink getupdates.
type InboundMessage struct {
	MessageID    string
	FromUserID   string
	ContextToken string
	Text         string
	Attachments  []InboundMedia
}

// InboundMedia represents an encrypted image or file attachment delivered via WeChat CDN.
type InboundMedia struct {
	Kind              string // "image" | "file"
	Filename          string
	EncryptQueryParam string
	FullURL           string
	AESKeyHex         string
	AESKeyBase64      string
}
