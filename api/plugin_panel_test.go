package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gigabytegrove/monita/mode"
	"github.com/gigabytegrove/monita/model"
	"github.com/gigabytegrove/monita/plugin"
	"github.com/gigabytegrove/monita/plugin/builtin"
	"github.com/gigabytegrove/monita/test"
	"github.com/gigabytegrove/monita/test/testdb"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPluginPanel(t *testing.T) {
	mode.Set(mode.TestDev)
	db := testdb.NewDB(t)
	defer db.Close()
	for _, id := range []uint{1, 2} {
		db.User(id)
	}
	admin, err := db.GetUserByID(1)
	require.NoError(t, err)
	admin.Admin = true
	require.NoError(t, db.UpdateUser(admin))
	manager, err := plugin.NewManager(db, "", gin.New().Group("/plugin/:id/custom/"), nil, builtin.All()...)
	require.NoError(t, err)
	a := &PluginAPI{DB: db, Manager: manager}

	call := func(user, id uint, body string, handler gin.HandlerFunc) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodPut, "/", strings.NewReader(body))
		test.WithUser(ctx, user)
		ctx.AddParam("id", jsonNumber(id))
		handler(ctx)
		ctx.Writer.WriteHeaderNow()
		return recorder
	}
	id := func(user uint, key string) uint {
		conf, err := db.GetPluginConfByUserAndPath(user, "github.com/gigabytegrove/monita/plugin/builtin/"+key)
		require.NoError(t, err)
		return conf.ID
	}
	list := func(user uint) []model.PluginConfExternal {
		var plugins []model.PluginConfExternal
		require.NoError(t, json.Unmarshal(call(user, 0, "", a.GetPlugins).Body.Bytes(), &plugins))
		return plugins
	}
	assert.Len(t, list(1), 6)
	assert.Len(t, list(2), 2, "other users only see what they can use")
	assert.True(t, list(1)[0].BuiltIn)

	uptime := id(1, "uptime")
	assert.Equal(t, 404, call(2, uptime, "", a.GetPanel).Code)
	assert.Equal(t, 403, call(2, id(2, "uptime"), "", a.GetPanel).Code)
	assert.Equal(t, 403, call(2, id(2, "uptime"), `{}`, a.UpdatePanel).Code)
	assert.Equal(t, 403, call(2, id(2, "uptime"), "", a.EnablePlugin).Code)
	assert.Equal(t, 400, call(1, uptime, "", a.UninstallPlugin).Code)
	assert.Equal(t, 400, call(1, uptime, "", a.CheckNow).Code)

	good := `{"checks":[{"name":"Größe / \"x\"","address":"https://example.com","self_signed":true}],"every_seconds":120,"timeout_seconds":5,"failures":3,"priority":7}`
	saved := call(1, uptime, good, a.UpdatePanel)
	assert.Equal(t, 200, saved.Code)
	assert.Equal(t, 400, call(1, uptime, `{"every_seconds":1}`, a.UpdatePanel).Code)
	assert.Equal(t, 400, call(1, uptime, `{"every_seconds":"often"}`, a.UpdatePanel).Code)
	var panel pluginPanel
	require.NoError(t, json.Unmarshal(call(1, uptime, "", a.GetPanel).Body.Bytes(), &panel))
	assert.EqualValues(t, 120, panel.Values["every_seconds"], "a refused change keeps the old settings")
	assert.Equal(t, `Größe / "x"`, panel.Values["checks"].([]any)[0].(map[string]any)["name"])
	assert.Equal(t, "Off", panel.Status.Text)
	assert.Contains(t, call(1, uptime, "", a.GetConfig).Body.String(), "every_seconds: 120", "the YAML shows the same settings")
}

func jsonNumber(id uint) string {
	raw, _ := json.Marshal(id)
	return string(raw)
}
