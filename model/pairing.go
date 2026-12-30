package model

import "time"

// Client kinds reported by first-party Monita apps.
const (
	ClientKindAndroid       = "android"
	ClientKindChrome        = "chrome"
	ClientKindHomeAssistant = "home-assistant"
	ClientKindWeb           = "web"
	ClientKindOther         = "other"
)

// NormalizeClientKind returns a supported client kind.
func NormalizeClientKind(kind string) string {
	switch kind {
	case ClientKindAndroid, ClientKindChrome, ClientKindHomeAssistant, ClientKindWeb:
		return kind
	default:
		return ClientKindOther
	}
}

// PairingCode is a short-lived, single-use code that signs in one new client.
// Only a hash of the code is stored.
type PairingCode struct {
	ID               uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID           uint       `gorm:"index" json:"-"`
	CodeHash         string     `gorm:"type:varchar(64);uniqueIndex" json:"-"`
	MFAAuthenticated bool       `gorm:"not null;default:false" json:"-"`
	ExpiresAt        time.Time  `gorm:"index" json:"expiresAt"`
	UsedAt           *time.Time `json:"usedAt,omitempty"`
	ClientID         uint       `json:"clientId,omitempty"`
	ClientName       string     `gorm:"type:text" json:"clientName,omitempty"`
	ClientKind       string     `gorm:"type:varchar(24)" json:"clientKind,omitempty"`
	CreatedAt        time.Time  `json:"createdAt"`
}

// UpcomingItem is something automation will do next for one user.
type UpcomingItem struct {
	Type        string    `json:"type"`
	At          time.Time `json:"at"`
	Title       string    `json:"title"`
	ChannelID   uint      `json:"channelId,omitempty"`
	ChannelName string    `json:"channelName,omitempty"`
	MessageID   uint      `json:"messageId,omitempty"`
	Target      string    `json:"target,omitempty"`
	Count       int64     `json:"count,omitempty"`
}
