package api

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"
	"sync"

	"github.com/gigabytegrove/monita/auth/password"
	"github.com/gigabytegrove/monita/database"
	"github.com/gigabytegrove/monita/model"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// SetupDatabase is the storage used by first-run setup.
type SetupDatabase interface {
	SetupRequired() (bool, error)
	CompleteSetup(owner *model.User, publicURL string) error
	GetUserByName(name string) (*model.User, error)
	CreateAuditEvent(event *model.AuditEvent) error
}

// SetupAPI creates the owner of a new server. It is only usable while no
// administrator exists, and only with the code printed in the server log.
type SetupAPI struct {
	DB               SetupDatabase
	Users            *UserAPI
	LocalAuthEnabled bool

	mu       sync.Mutex
	codeHash string
}

type setupParams struct {
	Code      string `json:"code" binding:"required,max=32"`
	Username  string `json:"username" binding:"required,max=120"`
	Password  string `json:"password" binding:"required,max=512"`
	PublicURL string `json:"publicUrl" binding:"max=300"`
}

// Prepare creates and logs a setup code when the server has no administrator.
func (a *SetupAPI) Prepare() error {
	if !a.LocalAuthEnabled {
		return nil
	}
	required, err := a.DB.SetupRequired()
	if err != nil || !required {
		return err
	}
	code, err := newShortCode()
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.codeHash = hashShortCode(code)
	a.mu.Unlock()
	log.Info().Str("setup_code", code).Msg("Monita is ready to set up. Open it in your browser and enter this setup code")
	return nil
}

func (a *SetupAPI) required() (bool, error) {
	a.mu.Lock()
	pending := a.codeHash != ""
	a.mu.Unlock()
	if !pending {
		return false, nil
	}
	return a.DB.SetupRequired()
}

// Status tells the web app whether to show the first-run setup.
func (a *SetupAPI) Status(ctx *gin.Context) {
	ctx.Header("Cache-Control", "no-store")
	required, err := a.required()
	if successOrAbort(ctx, 500, err) {
		ctx.JSON(200, gin.H{"required": required})
	}
}

// matches compares a typed setup code in constant time. The caller holds the lock.
func (a *SetupAPI) matches(code string) bool {
	return a.codeHash != "" && subtle.ConstantTimeCompare([]byte(a.codeHash), []byte(hashShortCode(code))) == 1
}

// Complete creates the owner account.
func (a *SetupAPI) Complete(ctx *gin.Context) {
	ctx.Header("Cache-Control", "no-store")
	params := setupParams{}
	if err := ctx.ShouldBindJSON(&params); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "errorDescription": "Fill in the setup code, username and password."})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.codeHash == "" {
		ctx.AbortWithError(http.StatusConflict, database.ErrSetupComplete)
		return
	}
	if !a.matches(params.Code) {
		_ = a.DB.CreateAuditEvent(&model.AuditEvent{Action: "setup_failed", Target: "owner", IPAddress: ctx.ClientIP()})
		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "invalid_setup_code", "errorDescription": "That setup code doesn't match. Check the server log for the latest one."})
		return
	}
	username := strings.TrimSpace(params.Username)
	if username == "" || strings.Contains(username, ":") {
		ctx.AbortWithError(http.StatusBadRequest, errors.New("choose a username without a colon"))
		return
	}
	if err := a.Users.validatePassword(params.Password); err != nil {
		ctx.AbortWithError(http.StatusBadRequest, err)
		return
	}
	publicURL, err := cleanPublicURL(params.PublicURL)
	if err != nil {
		ctx.AbortWithError(http.StatusBadRequest, err)
		return
	}
	existing, err := a.DB.GetUserByName(username)
	if !successOrAbort(ctx, 500, err) {
		return
	}
	if existing != nil {
		ctx.AbortWithError(http.StatusBadRequest, errors.New("username already exists"))
		return
	}
	hash, err := password.CreatePassword(params.Password, a.Users.PasswordStrength)
	if !successOrAbort(ctx, 500, err) {
		return
	}
	owner := &model.User{Name: username, Pass: hash}
	if err := a.DB.CompleteSetup(owner, publicURL); err != nil {
		if errors.Is(err, database.ErrSetupComplete) {
			a.codeHash = ""
			ctx.AbortWithError(http.StatusConflict, err)
			return
		}
		ctx.AbortWithError(500, err)
		return
	}
	a.codeHash = ""
	if !successOrAbort(ctx, 500, a.Users.UserChangeNotifier.fireUserAdded(owner.ID)) {
		return
	}
	_ = a.DB.CreateAuditEvent(&model.AuditEvent{
		UserID: owner.ID, Username: owner.Name, Action: "setup_completed", Target: "owner", IPAddress: ctx.ClientIP(),
	})
	ctx.JSON(200, gin.H{"username": owner.Name})
}
