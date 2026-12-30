package api

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gigabytegrove/monita/auth"
	"github.com/gigabytegrove/monita/model"
	"github.com/gin-gonic/gin"
)

const (
	pairingLifetime = 10 * time.Minute
	pairingLength   = 8
	// No 0/O, 1/I/L or U, so a code can be read aloud and typed.
	pairingAlphabet = "23456789ABCDEFGHJKMNPQRSTVWXYZ"
)

// PairingDatabase is the storage used for one-time pairing codes.
type PairingDatabase interface {
	CreatePairingCode(item *model.PairingCode) error
	GetPairingCode(userID, id uint) (*model.PairingCode, error)
	DeletePairingCode(userID, id uint) error
	RedeemPairingCode(codeHash string, now time.Time, client *model.Client) (*model.PairingCode, error)
	UpdateClientApp(id uint, kind, version string) error
	GetUserByID(id uint) (*model.User, error)
	GetSecurityPolicy() (model.SecurityPolicy, error)
	GetPublicURL() (string, error)
	SetPublicURL(value string) error
	CreateAuditEvent(event *model.AuditEvent) error
	GetUpcoming(userID uint, now time.Time) ([]*model.UpcomingItem, error)
}

// PairingAPI connects phones, browsers and Home Assistant with one short code.
type PairingAPI struct {
	DB  PairingDatabase
	Now func() time.Time
}

func (a *PairingAPI) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

type redeemParams struct {
	Code       string `json:"code" binding:"required,max=32"`
	Name       string `json:"name" binding:"required,max=120"`
	Kind       string `json:"kind" binding:"max=24"`
	AppVersion string `json:"appVersion" binding:"max=40"`
}

type clientAppParams struct {
	Kind       string `json:"kind" binding:"required,max=24"`
	AppVersion string `json:"appVersion" binding:"max=40"`
}

type publicURLParams struct {
	URL string `json:"url" binding:"max=300"`
}

// newShortCode returns a random code such as 7KQ4-M2XD.
func newShortCode() (string, error) {
	out := make([]byte, 0, pairingLength+1)
	limit := big.NewInt(int64(len(pairingAlphabet)))
	for i := 0; i < pairingLength; i++ {
		n, err := rand.Int(rand.Reader, limit)
		if err != nil {
			return "", err
		}
		if i == pairingLength/2 {
			out = append(out, '-')
		}
		out = append(out, pairingAlphabet[n.Int64()])
	}
	return string(out), nil
}

// hashShortCode ignores case, spaces and dashes so typed codes still match.
func hashShortCode(code string) string {
	clean := strings.Map(func(r rune) rune {
		if (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') {
			return r
		}
		return -1
	}, strings.ToUpper(code))
	sum := sha256.Sum256([]byte(clean))
	return hex.EncodeToString(sum[:])
}

// cleanPublicURL accepts an absolute http(s) address without credentials.
func cleanPublicURL(raw string) (string, error) {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	if raw == "" {
		return "", nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" ||
		parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", errors.New("enter a full address such as https://monita.example.com")
	}
	return raw, nil
}

// Create issues a code for the signed-in user. The code is returned once.
func (a *PairingAPI) Create(ctx *gin.Context) {
	ctx.Header("Cache-Control", "no-store")
	code, err := newShortCode()
	if !successOrAbort(ctx, 500, err) {
		return
	}
	item := &model.PairingCode{
		UserID: auth.GetUserID(ctx), CodeHash: hashShortCode(code), ExpiresAt: a.now().Add(pairingLifetime),
	}
	if client := auth.GetClient(ctx); client != nil {
		item.MFAAuthenticated = client.MFAAuthenticated
	}
	if !successOrAbort(ctx, 500, a.DB.CreatePairingCode(item)) {
		return
	}
	publicURL, err := a.DB.GetPublicURL()
	if !successOrAbort(ctx, 500, err) {
		return
	}
	ctx.JSON(200, gin.H{"id": item.ID, "code": code, "expiresAt": item.ExpiresAt, "publicUrl": publicURL})
}

// Status lets the page that shows a code see when it has been used.
func (a *PairingAPI) Status(ctx *gin.Context) {
	withID(ctx, "id", func(id uint) {
		item, err := a.DB.GetPairingCode(auth.GetUserID(ctx), id)
		if !successOrAbort(ctx, 500, err) {
			return
		}
		if item == nil {
			ctx.AbortWithError(404, errors.New("pairing code does not exist"))
			return
		}
		ctx.JSON(200, gin.H{
			"used": item.UsedAt != nil, "expired": item.UsedAt == nil && !item.ExpiresAt.After(a.now()),
			"clientId": item.ClientID, "clientName": item.ClientName, "clientKind": item.ClientKind,
		})
	})
}

// Cancel removes an unused code.
func (a *PairingAPI) Cancel(ctx *gin.Context) {
	withID(ctx, "id", func(id uint) {
		successOrAbort(ctx, 500, a.DB.DeletePairingCode(auth.GetUserID(ctx), id))
	})
}

// Redeem exchanges a code for a normal, non-elevated client session.
func (a *PairingAPI) Redeem(ctx *gin.Context) {
	ctx.Header("Cache-Control", "no-store")
	params := redeemParams{}
	if err := ctx.ShouldBindJSON(&params); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid_request"})
		return
	}
	name := strings.TrimSpace(params.Name)
	if name == "" {
		name = "Monita app"
	}
	policy, err := a.DB.GetSecurityPolicy()
	if !successOrAbort(ctx, 500, err) {
		return
	}
	minutes := policy.SessionInactivityMinutes
	if minutes <= 0 {
		minutes = model.DefaultSessionInactivityMinutes
	}
	tokenPublic, tokenPrivate := generateClientToken()
	client := &model.Client{
		Name: name, Token: tokenPublic, ExpiresAfterInactivitySeconds: uint(minutes * 60),
		Kind: model.NormalizeClientKind(params.Kind), AppVersion: strings.TrimSpace(params.AppVersion),
	}
	item, err := a.DB.RedeemPairingCode(hashShortCode(params.Code), a.now(), client)
	if !successOrAbort(ctx, 500, err) {
		return
	}
	if item == nil {
		_ = a.DB.CreateAuditEvent(&model.AuditEvent{Action: "pairing_failed", Target: "client", IPAddress: ctx.ClientIP()})
		ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "invalid_or_expired_code"})
		return
	}
	user, err := a.DB.GetUserByID(item.UserID)
	if !successOrAbort(ctx, 500, err) {
		return
	}
	username := ""
	if user != nil {
		username = user.Name
	}
	_ = a.DB.CreateAuditEvent(&model.AuditEvent{
		UserID: item.UserID, Username: username, Action: "client_paired", Target: name, IPAddress: ctx.ClientIP(),
	})
	ctx.JSON(200, gin.H{"id": client.ID, "token": tokenPrivate, "name": client.Name, "username": username})
}

// UpdateCurrentApp records the app and version of the calling client.
func (a *PairingAPI) UpdateCurrentApp(ctx *gin.Context) {
	client := auth.GetClient(ctx)
	if client == nil {
		ctx.AbortWithError(400, errors.New("a client session is required"))
		return
	}
	params := clientAppParams{}
	if err := ctx.Bind(&params); err != nil {
		return
	}
	kind := model.NormalizeClientKind(params.Kind)
	if successOrAbort(ctx, 500, a.DB.UpdateClientApp(client.ID, kind, strings.TrimSpace(params.AppVersion))) {
		ctx.JSON(200, gin.H{"kind": kind, "appVersion": strings.TrimSpace(params.AppVersion)})
	}
}

// GetPublicURL returns the address other devices should use.
func (a *PairingAPI) GetPublicURL(ctx *gin.Context) {
	value, err := a.DB.GetPublicURL()
	if successOrAbort(ctx, 500, err) {
		ctx.JSON(200, gin.H{"url": value})
	}
}

// SetPublicURL saves the address other devices should use.
func (a *PairingAPI) SetPublicURL(ctx *gin.Context) {
	params := publicURLParams{}
	if err := ctx.Bind(&params); err != nil {
		return
	}
	value, err := cleanPublicURL(params.URL)
	if err != nil {
		ctx.AbortWithError(400, err)
		return
	}
	if successOrAbort(ctx, 500, a.DB.SetPublicURL(value)) {
		ctx.JSON(200, gin.H{"url": value})
	}
}

// Upcoming lists what automation will do next for the signed-in user.
func (a *PairingAPI) Upcoming(ctx *gin.Context) {
	items, err := a.DB.GetUpcoming(auth.GetUserID(ctx), a.now())
	if successOrAbort(ctx, 500, err) {
		ctx.JSON(200, items)
	}
}
