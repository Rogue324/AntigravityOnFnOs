package telegram

// BotConfig holds persistent Telegram bot configuration stored in ${TRIM_PKGVAR}/telegram.json.
type BotConfig struct {
	Enabled         bool     `json:"enabled"`
	BotToken        string   `json:"bot_token"`
	BotID           int64    `json:"bot_id,omitempty"`
	BotUsername     string   `json:"bot_username,omitempty"`
	OwnerUserID     string   `json:"owner_user_id,omitempty"`
	Workspace       string   `json:"workspace,omitempty"`
	Model           string   `json:"model,omitempty"`
	Effort          string   `json:"effort,omitempty"`
	PermissionMode  string   `json:"permission_mode,omitempty"`
	AllowPrivate    bool     `json:"allow_private"`
	AllowGroup      bool     `json:"allow_group"`
	RestrictToOwner bool     `json:"restrict_to_owner"`
	AllowedUsers    []string `json:"allowed_users,omitempty"`
	AllowedChats    []string `json:"allowed_chats,omitempty"`
	CreatedAt       string   `json:"created_at,omitempty"`
	ConnectedAt     string   `json:"connected_at,omitempty"`
}

// PublicBotConfig is the sanitized configuration returned to the frontend.
type PublicBotConfig struct {
	Configured      bool     `json:"configured"`
	Enabled         bool     `json:"enabled"`
	BotID           int64    `json:"bot_id,omitempty"`
	BotUsername     string   `json:"bot_username,omitempty"`
	TokenMasked     string   `json:"token_masked,omitempty"`
	OwnerUserID     string   `json:"owner_user_id,omitempty"`
	Workspace       string   `json:"workspace,omitempty"`
	Model           string   `json:"model,omitempty"`
	Effort          string   `json:"effort,omitempty"`
	PermissionMode  string   `json:"permission_mode,omitempty"`
	AllowPrivate    bool     `json:"allow_private"`
	AllowGroup      bool     `json:"allow_group"`
	RestrictToOwner bool     `json:"restrict_to_owner"`
	AllowedUsers    []string `json:"allowed_users"`
	AllowedChats    []string `json:"allowed_chats"`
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
	AllowPrivate    *bool     `json:"allow_private"`
	AllowGroup      *bool     `json:"allow_group"`
	RestrictToOwner *bool     `json:"restrict_to_owner"`
	AllowedUsers    *[]string `json:"allowed_users"`
	AllowedChats    *[]string `json:"allowed_chats"`
}

// BotState persists conversation-to-session mappings and long-poll update offset.
type BotState struct {
	Conversations map[string]string `json:"conversations"`
	LastUpdateID  int64             `json:"last_update_id,omitempty"`
	LastChatID    int64             `json:"last_chat_id,omitempty"`
}

// Status describes the live runtime state of the Telegram bot service.
type Status struct {
	Config          PublicBotConfig `json:"config"`
	ConnectionState string          `json:"connection_state"` // idle | connecting | connected | reconnecting | error
	Connected       bool            `json:"connected"`
	LastConnectedAt string          `json:"last_connected_at,omitempty"`
	LastError       string          `json:"last_error,omitempty"`
	CanSendTest     bool            `json:"can_send_test"`
	Logs            []string        `json:"logs"`
}

// Telegram Bot API wire types.

type User struct {
	ID        int64  `json:"id"`
	IsBot     bool   `json:"is_bot"`
	FirstName string `json:"first_name"`
	Username  string `json:"username,omitempty"`
}

type Chat struct {
	ID    int64  `json:"id"`
	Type  string `json:"type"` // private | group | supergroup | channel
	Title string `json:"title,omitempty"`
}

type PhotoSize struct {
	FileID   string `json:"file_id"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	FileSize int64  `json:"file_size,omitempty"`
}

type Document struct {
	FileID   string `json:"file_id"`
	FileName string `json:"file_name,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
	FileSize int64  `json:"file_size,omitempty"`
}

type Message struct {
	MessageID      int64       `json:"message_id"`
	From           *User       `json:"from,omitempty"`
	Chat           Chat        `json:"chat"`
	Text           string      `json:"text,omitempty"`
	Caption        string      `json:"caption,omitempty"`
	ReplyToMessage *Message    `json:"reply_to_message,omitempty"`
	Photo          []PhotoSize `json:"photo,omitempty"`
	Document       *Document   `json:"document,omitempty"`
}

type CallbackQuery struct {
	ID      string   `json:"id"`
	From    User     `json:"from"`
	Message *Message `json:"message,omitempty"`
	Data    string   `json:"data,omitempty"`
}

type Update struct {
	UpdateID      int64          `json:"update_id"`
	Message       *Message       `json:"message,omitempty"`
	CallbackQuery *CallbackQuery `json:"callback_query,omitempty"`
}

type InlineKeyboardButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data,omitempty"`
}

type InlineKeyboardMarkup struct {
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
}
