package plugin_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gigabytegrove/monita/mode"
	"github.com/gigabytegrove/monita/model"
	"github.com/gigabytegrove/monita/plugin"
	"github.com/gigabytegrove/monita/plugin/builtin"
	"github.com/gigabytegrove/monita/test/testdb"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const builtinPath = "github.com/gigabytegrove/monita/plugin/builtin/"

type inbox chan *model.MessageExternal

func (i inbox) Notify(_ uint, message *model.MessageExternal) { i <- message }

func TestBuiltInPlugins(t *testing.T) {
	mode.Set(mode.TestDev)
	db := testdb.NewDB(t)
	defer db.Close()
	db.User(5)
	admin, err := db.GetUserByID(5)
	require.NoError(t, err)
	admin.Admin = true
	require.NoError(t, db.UpdateUser(admin))
	db.User(6)

	engine, messages := gin.New(), make(inbox, 10)
	manager, err := plugin.NewManager(db, "", engine.Group("/plugin/:id/custom/"), messages, builtin.All()...)
	require.NoError(t, err)

	conf := func(user uint, key string) *model.PluginConf {
		found, err := db.GetPluginConfByUserAndPath(user, builtinPath+key)
		require.NoError(t, err)
		require.NotNil(t, found)
		return found
	}
	channels := func(user uint) int {
		apps, err := db.GetApplicationsByUser(user)
		require.NoError(t, err)
		return len(apps)
	}
	assert.Zero(t, channels(5), "no empty channels for plugins nobody uses")
	assert.False(t, conf(5, "uptime").Enabled)

	assert.Equal(t, plugin.ErrAdminOnly, manager.SetPluginEnabled(conf(6, "docker").ID, true))
	assert.Zero(t, channels(6))
	assert.Equal(t, plugin.ErrBuiltIn, manager.UninstallPlugin(builtinPath+"uptime"))
	_, err = manager.StagePluginUpdate(builtinPath+"uptime", "x.so", strings.NewReader("x"), plugin.InstallVerification{})
	assert.Equal(t, plugin.ErrBuiltIn, err)

	depot := conf(6, "repodepot")
	hook := fmt.Sprintf("/plugin/%d/custom/%s/events", depot.ID, depot.Token)
	send := func() int {
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, hook, strings.NewReader(`{"title":"nas went offline","event":"warning"}`)))
		return recorder.Code
	}
	assert.NotEqual(t, 204, send(), "it is off")
	require.NoError(t, manager.SetPluginEnabled(depot.ID, true))
	assert.Equal(t, 1, channels(6))
	assert.Equal(t, 204, send())
	select {
	case message := <-messages:
		assert.Equal(t, "nas went offline", message.Title)
		assert.Equal(t, conf(6, "repodepot").ApplicationID, message.ApplicationID)
	case <-time.After(5 * time.Second):
		t.Fatal("no message")
	}
	// Saving its state must not change the rest.
	saved := conf(6, "repodepot")
	assert.True(t, saved.Enabled)
	assert.Contains(t, string(saved.Storage), "nas went offline")
	assert.Equal(t, depot.Token, saved.Token)

	// Events keep arriving while the plugin is turned off and on again.
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 30 {
			send()
		}
	}()
	go func() {
		for range messages {
		}
	}()
	for range 5 {
		require.NoError(t, manager.SetPluginEnabled(depot.ID, false))
		require.NoError(t, manager.SetPluginEnabled(depot.ID, true))
	}
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("turning the plugin off and on blocked its events")
	}
	assert.Equal(t, 1, channels(6), "the channel is kept")
}
