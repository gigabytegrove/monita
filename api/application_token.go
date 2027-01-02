package api

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"

	"github.com/gigabytegrove/monita/auth"
	"github.com/gigabytegrove/monita/model"
	"github.com/gin-gonic/gin"
)

func (a *ApplicationAPI) encryptChannelToken(token string) (string, error) {
	if a.Secrets == nil {
		return "", errors.New("channel token secret store unavailable")
	}
	return a.Secrets.Encrypt(token)
}

func channelTokenMatches(stored, candidate string) bool {
	if stored == "" || candidate == "" {
		return false
	}

	if strings.HasPrefix(stored, "gtfy") {
		if !strings.HasPrefix(candidate, "gtfya.") ||
			strings.Count(candidate, ".") != 1 {
			return false
		}

		parsed, err := auth.ParseEnhancedToken(candidate)
		if err != nil {
			return false
		}

		return subtle.ConstantTimeCompare(
			[]byte(stored),
			[]byte(parsed.PublicForm()),
		) == 1
	}

	return subtle.ConstantTimeCompare(
		[]byte(stored),
		[]byte(candidate),
	) == 1
}

func (a *ApplicationAPI) withChannelTokenAccess(
	ctx *gin.Context,
	fn func(*model.Application),
) {
	ctx.Header("Cache-Control", "no-store, private")
	ctx.Header("Pragma", "no-cache")

	withID(ctx, "id", func(id uint) {
		app, err := a.DB.GetApplicationByID(id)
		if !successOrAbort(ctx, 500, err) {
			return
		}

		allowed, err := a.isOwnerOrAdmin(auth.GetUserID(ctx), app)
		if !successOrAbort(ctx, 500, err) {
			return
		}

		if app == nil || !allowed {
			ctx.AbortWithError(
				http.StatusNotFound,
				errors.New("channel not found"),
			)
			return
		}

		if app.Internal {
			ctx.AbortWithError(
				http.StatusForbidden,
				errors.New("internal channel tokens cannot be exported"),
			)
			return
		}

		fn(app)
	})
}

func (a *ApplicationAPI) GetChannelToken(ctx *gin.Context) {
	a.withChannelTokenAccess(ctx, func(app *model.Application) {
		if app.TokenEncrypted != "" {
			if a.Secrets == nil {
				ctx.AbortWithError(
					http.StatusServiceUnavailable,
					errors.New("channel token secret store unavailable"),
				)
				return
			}

			token, err := a.Secrets.Decrypt(app.TokenEncrypted)
			if err != nil || !channelTokenMatches(app.Token, token) {
				ctx.AbortWithError(
					http.StatusInternalServerError,
					errors.New("stored channel token could not be verified"),
				)
				return
			}

			ctx.JSON(http.StatusOK, gin.H{
				"available": true,
				"token":     token,
			})
			return
		}

		if app.Token != "" && !strings.HasPrefix(app.Token, "gtfy") {
			ctx.JSON(http.StatusOK, gin.H{
				"available": true,
				"token":     app.Token,
			})
			return
		}

		ctx.JSON(http.StatusOK, gin.H{
			"available": false,
		})
	})
}

type channelTokenImporter interface {
	StoreChannelToken(id uint, expectedToken, encrypted string) error
}

func (a *ApplicationAPI) ImportChannelToken(ctx *gin.Context) {
	a.withChannelTokenAccess(ctx, func(app *model.Application) {
		var request struct {
			Token string `json:"token" binding:"required,max=180"`
		}

		if err := ctx.ShouldBindJSON(&request); err != nil {
			ctx.AbortWithError(
				http.StatusBadRequest,
				errors.New("a valid channel token is required"),
			)
			return
		}

		token := strings.TrimSpace(request.Token)

		if !channelTokenMatches(app.Token, token) {
			ctx.AbortWithError(
				http.StatusBadRequest,
				errors.New("token does not match this channel"),
			)
			return
		}

		encrypted, err := a.encryptChannelToken(token)
		if !successOrAbort(ctx, 500, err) {
			return
		}

		db, ok := a.DB.(channelTokenImporter)
		if !ok {
			ctx.AbortWithError(
				http.StatusServiceUnavailable,
				errors.New("channel token import unavailable"),
			)
			return
		}

		if err := db.StoreChannelToken(app.ID, app.Token, encrypted); err != nil {
			ctx.AbortWithError(
				http.StatusConflict,
				errors.New("channel token could not be saved; retry"),
			)
			return
		}

		ctx.JSON(http.StatusOK, gin.H{"available": true})
	})
}
