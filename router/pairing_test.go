package router

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/gigabytegrove/monita/config"
	"github.com/gigabytegrove/monita/mode"
	"github.com/gigabytegrove/monita/model"
	"github.com/gigabytegrove/monita/test/testdb"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type pairingServer struct {
	t  *testing.T
	db *testdb.Database
	h  *gin.Engine
}

func newPairingServer(t *testing.T, withAdmin bool) *pairingServer {
	mode.Set(mode.TestDev)
	db := testdb.NewDB(t)
	if withAdmin {
		db = testdb.NewDBWithDefaultUser(t)
	}
	t.Cleanup(db.Close)
	h, closeable := Create(db.GormDatabase, &model.VersionInfo{Version: "1.0.0"}, &config.Configuration{PassStrength: 5, LocalAuthEnabled: true, UploadedImagesDir: t.TempDir()})
	t.Cleanup(closeable)
	return &pairingServer{t: t, db: db, h: h}
}

func (s *pairingServer) call(method, path, token string, body any) (int, map[string]any) {
	payload, err := json.Marshal(body)
	require.NoError(s.t, err)
	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if token == "admin" {
		req.SetBasicAuth("admin", "pw")
	} else if token != "" {
		req.Header.Set("X-Monita-Key", token)
	}
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, req)
	out := map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func TestPairingCodeSignsInExactlyOnce(t *testing.T) {
	s := newPairingServer(t, true)
	status, created := s.call("POST", "/pairing", "admin", nil)
	require.Equal(t, 200, status)
	code := created["code"].(string)
	assert.Regexp(t, regexp.MustCompile(`^[2-9A-HJKMNP-TV-Z]{4}-[2-9A-HJKMNP-TV-Z]{4}$`), code)

	status, _ = s.call("POST", "/pairing/redeem", "", map[string]any{"code": "AAAA-AAAA", "name": "x"})
	assert.Equal(t, 404, status)

	typed := " " + code[:4] + " " + code[5:]
	status, client := s.call("POST", "/pairing/redeem", "", map[string]any{"code": typed, "name": "Brad's phone", "kind": "android", "appVersion": "3.0"})
	require.Equal(t, 200, status)
	assert.Equal(t, "admin", client["username"])

	status, me := s.call("GET", "/current/user", client["token"].(string), nil)
	assert.Equal(t, 200, status)
	assert.Equal(t, "admin", me["name"])

	status, _ = s.call("POST", "/pairing/redeem", "", map[string]any{"code": code, "name": "second"})
	assert.Equal(t, 404, status)

	clients, err := s.db.GetClientsByUser(1)
	require.NoError(t, err)
	require.Len(t, clients, 1)
	assert.Equal(t, "android", clients[0].Kind)
	assert.Nil(t, clients[0].ElevatedUntil)
	assert.NotZero(t, clients[0].ExpiresAfterInactivitySeconds)
}

func TestPairingNeedsSignIn(t *testing.T) {
	s := newPairingServer(t, true)
	status, _ := s.call("POST", "/pairing", "", nil)
	assert.Equal(t, http.StatusUnauthorized, status)
}

func TestPairingExpiresAndKeepsMFAState(t *testing.T) {
	s := newPairingServer(t, true)
	now := time.Now()
	require.NoError(t, s.db.CreatePairingCode(&model.PairingCode{UserID: 1, CodeHash: "old", ExpiresAt: now.Add(-time.Second)}))
	item, err := s.db.RedeemPairingCode("old", now, &model.Client{Name: "a", Token: "a"})
	require.NoError(t, err)
	assert.Nil(t, item)

	require.NoError(t, s.db.CreatePairingCode(&model.PairingCode{UserID: 1, CodeHash: "new", MFAAuthenticated: true, ExpiresAt: now.Add(time.Minute)}))
	client := &model.Client{Name: "b", Token: "b"}
	item, err = s.db.RedeemPairingCode("new", now, client)
	require.NoError(t, err)
	require.NotNil(t, item)
	assert.True(t, client.MFAAuthenticated)
}

func TestPairingGuessesAreLimited(t *testing.T) {
	s := newPairingServer(t, true)
	last := 0
	for i := 0; i < 11; i++ {
		last, _ = s.call("POST", "/pairing/redeem", "", map[string]any{"code": "BBBB-BBBB", "name": "x"})
	}
	assert.Equal(t, http.StatusTooManyRequests, last)
}

func TestFirstRunSetup(t *testing.T) {
	var out bytes.Buffer
	previous := log.Logger
	log.Logger = zerolog.New(&out)
	defer func() { log.Logger = previous }()
	s := newPairingServer(t, false)
	match := regexp.MustCompile(`"setup_code":"([^"]+)"`).FindSubmatch(out.Bytes())
	require.Len(t, match, 2, "the setup code is logged")

	_, state := s.call("GET", "/setup", "", nil)
	assert.Equal(t, true, state["required"])

	owner := map[string]any{"code": "AAAA-AAAA", "username": "brad", "password": "a long enough password", "publicUrl": "https://monita.example.com/"}
	status, _ := s.call("POST", "/setup", "", owner)
	assert.Equal(t, http.StatusForbidden, status)

	owner["code"] = string(match[1])
	status, _ = s.call("POST", "/setup", "", owner)
	require.Equal(t, 200, status)
	user, err := s.db.GetUserByName("brad")
	require.NoError(t, err)
	assert.True(t, user.Admin)
	url, err := s.db.GetPublicURL()
	require.NoError(t, err)
	assert.Equal(t, "https://monita.example.com", url)

	owner["username"] = "intruder"
	status, _ = s.call("POST", "/setup", "", owner)
	assert.Equal(t, http.StatusConflict, status)
	_, state = s.call("GET", "/setup", "", nil)
	assert.Equal(t, false, state["required"])
}

func TestSetupIsClosedWhenAnAdminExists(t *testing.T) {
	s := newPairingServer(t, true)
	_, state := s.call("GET", "/setup", "", nil)
	assert.Equal(t, false, state["required"])
	status, _ := s.call("POST", "/setup", "", map[string]any{"code": "AAAA-AAAA", "username": "x", "password": "a long enough password"})
	assert.Equal(t, http.StatusConflict, status)
}

func TestUpcomingStopsAfterAcknowledgementAndMessageCanBeArchived(t *testing.T) {
	s := newPairingServer(t, true)
	app := &model.Application{Name: "Servers", Token: "app", UserID: 1}
	require.NoError(t, s.db.CreateApplication(app))
	msg := &model.Message{ApplicationID: app.ID, Title: "web-02 stopped responding", Priority: 8, Date: time.Now()}
	require.NoError(t, s.db.CreateMessage(msg))
	rule := &model.EscalationRule{Name: "r", SourceApplicationID: app.ID, TargetType: "user", TargetID: 1, Enabled: true, DelayMinutes: 10}
	require.NoError(t, s.db.DB.Create(rule).Error)
	require.NoError(t, s.db.QueueEscalation(&model.EscalationState{RuleID: rule.ID, MessageID: msg.ID, DueAt: time.Now().Add(10 * time.Minute)}))

	items, err := s.db.GetUpcoming(1, time.Now())
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "admin", items[0].Target)
	assert.Equal(t, "Servers", items[0].ChannelName)
	other, err := s.db.GetUpcoming(99, time.Now())
	require.NoError(t, err)
	assert.Empty(t, other)

	status, _ := s.call("POST", "/message/1/acknowledgement", "admin", nil)
	assert.Equal(t, 200, status)
	status, _ = s.call("POST", "/message/1/archive", "admin", nil)
	assert.Equal(t, 200, status)
	items, err = s.db.GetUpcoming(1, time.Now())
	require.NoError(t, err)
	assert.Empty(t, items)
}
