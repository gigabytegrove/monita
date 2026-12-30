package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gigabytegrove/monita/config"
	"github.com/gigabytegrove/monita/mode"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCorsConfig(t *testing.T) {
	mode.Set(mode.Prod)
	serverConf := config.Configuration{}
	serverConf.Server.Cors.AllowOrigins = []string{"http://monita\\.test|http://push\\.monita\\.test", "http://other\\.monita\\.test"}
	serverConf.Server.Cors.AllowHeaders = []string{"content-type"}
	serverConf.Server.Cors.AllowMethods = []string{"GET"}

	actual := CorsConfig(&serverConf)
	allowF := actual.AllowOriginFunc
	actual.AllowOriginFunc = nil // func cannot be checked with equal

	assert.Equal(t, cors.Config{
		AllowAllOrigins:        false,
		AllowHeaders:           []string{"content-type"},
		AllowMethods:           []string{"GET"},
		MaxAge:                 12 * time.Hour,
		AllowBrowserExtensions: true,
	}, actual)
	assert.NotNil(t, allowF)
	assert.True(t, allowF("http://monita.test"))
	assert.True(t, allowF("http://push.monita.test"))
	assert.True(t, allowF("http://other.monita.test"))
	assert.False(t, allowF("http://monita.test.evil.net"))
	assert.False(t, allowF("http://evil-monita.test"))
}

func TestEmptyCorsConfigWithResponseHeaders(t *testing.T) {
	mode.Set(mode.Prod)
	serverConf := config.Configuration{}
	serverConf.Server.ResponseHeaders = map[string]string{"Access-control-allow-origin": "https://example.com"}

	actual := CorsConfig(&serverConf)
	assert.NotNil(t, actual.AllowOriginFunc)
	actual.AllowOriginFunc = nil // func cannot be checked with equal

	assert.Equal(t, cors.Config{
		AllowAllOrigins:        false,
		AllowOrigins:           []string{"https://example.com"},
		MaxAge:                 12 * time.Hour,
		AllowBrowserExtensions: true,
	}, actual)
}

func TestNativeExtensionCORS(t *testing.T) {
	conf := &config.Configuration{}
	conf.Server.Cors.AllowOrigins = []string{"https://approved.example"}
	conf.Server.Cors.AllowMethods = []string{"GET"}
	conf.Server.Cors.AllowHeaders = []string{"Content-Type"}
	g := gin.New()
	// Mimic a configured response header before CORS runs.
	g.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Credentials", "true")
	})
	g.Use(CorsMiddleware(conf))
	g.POST("/auth/local/client", func(c *gin.Context) { c.Status(http.StatusUnauthorized) })
	g.GET("/application", func(c *gin.Context) { c.Status(http.StatusUnauthorized) })
	g.POST("/auth/local/login", func(c *gin.Context) { c.Status(http.StatusUnauthorized) })
	g.OPTIONS("/*any")

	for _, tc := range []struct {
		name, origin, method, path, key, cookie, preflightMethod, preflightHeaders string
		want int
		native bool
	}{
		{"first extension login", "chrome-extension://aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "POST", "/auth/local/client", "", "", "", "", 401, true},
		{"different extension login", "chrome-extension://bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "POST", "/auth/local/client", "", "", "", "", 401, true},
		{"firefox login", "moz-extension://01234567-89ab-cdef-0123-456789abcdef", "POST", "/auth/local/client", "", "", "", "", 401, true},
		{"explicit header", "chrome-extension://bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "GET", "/application", "invalid-test-proof", "", "", "", 401, true},
		{"login preflight", "chrome-extension://bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "OPTIONS", "/auth/local/client", "", "", "POST", "authorization,content-type,x-monita-mfa-code", 204, true},
		{"pairing preflight", "chrome-extension://bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "OPTIONS", "/pairing/redeem", "", "", "POST", "content-type", 204, true},
		{"api preflight", "chrome-extension://bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "OPTIONS", "/application", "", "", "GET", "x-monita-key", 204, true},
		{"cookie request", "chrome-extension://bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "GET", "/application", "invalid-test-proof", "monita-client-token=test", "", "", 403, false},
		{"web login unchanged", "chrome-extension://bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "POST", "/auth/local/login", "", "", "", "", 403, false},
		{"unapproved website", "https://evil.example", "GET", "/application", "invalid-test-proof", "", "", "", 403, false},
		{"unapproved website native login", "https://evil.example", "POST", "/auth/local/client", "", "", "", "", 403, false},
		{"approved website unchanged", "https://approved.example", "GET", "/application", "", "monita-client-token=test", "", "", 401, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("Origin", tc.origin)
			if tc.key != "" { req.Header.Set(headerName, tc.key) }
			if tc.cookie != "" { req.Header.Set("Cookie", tc.cookie) }
			if tc.preflightMethod != "" { req.Header.Set("Access-Control-Request-Method", tc.preflightMethod) }
			if tc.preflightHeaders != "" { req.Header.Set("Access-Control-Request-Headers", tc.preflightHeaders) }
			w := httptest.NewRecorder()
			g.ServeHTTP(w, req)
			assert.Equal(t, tc.want, w.Code)
			if tc.native {
				assert.Equal(t, tc.origin, w.Header().Get("Access-Control-Allow-Origin"))
				assert.Empty(t, w.Header().Get("Access-Control-Allow-Credentials"))
				if tc.method == http.MethodOptions {
					assert.Contains(t, w.Header().Get("Access-Control-Allow-Headers"), "X-Monita-Key")
				}
			}
		})
	}
}
