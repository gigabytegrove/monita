package api

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gigabytegrove/monita/auth"
	"github.com/gigabytegrove/monita/model"
	"github.com/gigabytegrove/monita/test"
	"github.com/gigabytegrove/monita/test/testdb"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestChannelTokenAccessAndPersistence(t *testing.T) {
	db := testdb.NewDB(t)
	defer db.Close()

	db.User(5)
	db.User(6)
	db.AdminUser(7)

	public, private := auth.GenerateApplicationToken()
	_, unrelated := auth.GenerateApplicationToken()

	app := &model.Application{
		Name:   "Maintenance test channel",
		UserID: 5,
		Token:  public,
	}

	require.NoError(t, db.CreateApplication(app))

	handler := ApplicationAPI{
		DB:      db,
		Secrets: db.Secrets,
	}

	request := func(
		user uint,
		method string,
		token string,
		fn func(*gin.Context),
	) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)

		body, err := json.Marshal(map[string]string{
			"token": token,
		})
		require.NoError(t, err)

		ctx.Request = httptest.NewRequest(
			method,
			"/application/token",
			bytes.NewReader(body),
		)
		ctx.Request.Header.Set("Content-Type", "application/json")
		ctx.Params = gin.Params{
			{Key: "id", Value: "1"},
		}

		test.WithUser(ctx, user)
		fn(ctx)

		return recorder
	}

	// An old enhanced token cannot be reconstructed from its public key.
	resp := request(5, "GET", "", handler.GetChannelToken)
	require.Equal(t, 200, resp.Code)
	require.JSONEq(t, `{"available":false}`, resp.Body.String())
	require.Contains(t, resp.Header().Get("Cache-Control"), "no-store")

	// An unrelated user cannot reveal or import the key.
	resp = request(6, "GET", "", handler.GetChannelToken)
	require.Equal(t, 404, resp.Code)

	resp = request(6, "PUT", private, handler.ImportChannelToken)
	require.Equal(t, 404, resp.Code)

	// An invalid key cannot replace the channel's actual key.
	resp = request(5, "PUT", unrelated, handler.ImportChannelToken)
	require.Equal(t, 400, resp.Code)

	// The public verifier itself is not an importable private token.
	resp = request(5, "PUT", public, handler.ImportChannelToken)
	require.Equal(t, 400, resp.Code)

	// Importing a matching private token preserves authentication.
	resp = request(5, "PUT", private, handler.ImportChannelToken)
	require.Equal(t, 200, resp.Code)

	stored, err := db.GetApplicationByID(app.ID)
	require.NoError(t, err)
	require.NotNil(t, stored)
	require.Equal(t, public, stored.Token)
	require.NotEmpty(t, stored.TokenEncrypted)
	require.NotEqual(t, private, stored.TokenEncrypted)

	// Owners and administrators can retrieve the same private token.
	for _, user := range []uint{5, 7} {
		resp = request(user, "GET", "", handler.GetChannelToken)
		require.Equal(t, 200, resp.Code)

		var result struct {
			Available bool   `json:"available"`
			Token     string `json:"token"`
		}

		require.NoError(
			t,
			json.Unmarshal(resp.Body.Bytes(), &result),
		)

		require.True(t, result.Available)
		require.True(t, result.Token == private)
	}

	// Ordinary channel metadata updates do not destroy saved credentials.
	stored.Name = "Renamed channel"
	stored.TokenEncrypted = ""

	require.NoError(t, db.UpdateApplication(stored))

	saved, err := db.GetApplicationByID(app.ID)
	require.NoError(t, err)
	require.Equal(t, public, saved.Token)
	require.NotEmpty(t, saved.TokenEncrypted)

	// An explicit rotation invalidates the old verifier.
	newPublic, newPrivate := auth.GenerateApplicationToken()

	encrypted, err := db.Secrets.Encrypt(newPrivate)
	require.NoError(t, err)

	require.NoError(t, db.RotateChannelToken(
		app.ID,
		public,
		newPublic,
		encrypted,
	))

	require.Error(t, db.StoreChannelToken(
		app.ID,
		public,
		encrypted,
	))

	// A stale metadata update cannot restore the previous key.
	require.NoError(t, db.UpdateApplication(stored))

	saved, err = db.GetApplicationByID(app.ID)
	require.NoError(t, err)
	require.Equal(t, newPublic, saved.Token)

	recovered, err := db.Secrets.Decrypt(saved.TokenEncrypted)
	require.NoError(t, err)
	require.True(t, recovered == newPrivate)
}
