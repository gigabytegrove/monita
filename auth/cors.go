package auth

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gigabytegrove/monita/config"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// CorsConfig generates a config to use in gin cors middleware based on server configuration.
func CorsConfig(conf *config.Configuration) cors.Config {
	corsConf := cors.Config{
		MaxAge:                 12 * time.Hour,
		AllowBrowserExtensions: true,
	}
	compiledOrigins := config.CompileAllowedOrigins(conf.Server.Cors.AllowOrigins)
	corsConf.AllowMethods = conf.Server.Cors.AllowMethods
	corsConf.AllowHeaders = conf.Server.Cors.AllowHeaders
	corsConf.AllowOriginFunc = func(origin string) bool {
		return config.MatchesFully(compiledOrigins, strings.ToLower(origin))
	}
	if allowedOrigin := headerIgnoreCase(conf, "access-control-allow-origin"); allowedOrigin != "" && len(compiledOrigins) == 0 {
		corsConf.AllowOrigins = append(corsConf.AllowOrigins, allowedOrigin)
	}

	return corsConf
}

func headerIgnoreCase(conf *config.Configuration, search string) (value string) {
	for key, value := range conf.Server.ResponseHeaders {
		if strings.ToLower(key) == search {
			return value
		}
	}
	return ""
}

// CorsMiddleware separates credentialless native extension requests from the
// existing web CORS policy. Origin is not an identity or an authentication
// credential: the native login handler and API authentication still enforce
// passwords, MFA, signed client credentials, and permissions.
func CorsMiddleware(conf *config.Configuration) gin.HandlerFunc {
	web := cors.New(CorsConfig(conf))
	nativeConfig := cors.DefaultConfig()
	nativeConfig.AllowBrowserExtensions = true
	nativeConfig.AllowOriginFunc = isExtensionOrigin
	nativeConfig.AddAllowHeaders("Authorization", headerName, mfaHeaderName)
	native := cors.New(nativeConfig)

	return func(ctx *gin.Context) {
		if nativeExtensionRequest(ctx.Request) {
			// Never inherit credentialed CORS headers for the native path.
			ctx.Writer.Header().Del("Access-Control-Allow-Credentials")
			native(ctx)
			return
		}
		web(ctx)
	}
}

func isExtensionOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.User != nil || u.Port() != "" ||
		u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return false
	}
	for _, scheme := range cors.ExtensionSchemas {
		if strings.HasPrefix(origin, scheme) {
			return true
		}
	}
	return false
}

func nativeExtensionRequest(req *http.Request) bool {
	if !isExtensionOrigin(req.Header.Get("Origin")) || len(req.Header.Values("Cookie")) != 0 {
		return false
	}
	login := req.URL.Path == "/auth/local/client" || req.URL.Path == "/pairing/redeem"
	if req.Method == http.MethodOptions {
		if login && strings.EqualFold(req.Header.Get("Access-Control-Request-Method"), http.MethodPost) {
			return true
		}
		for _, name := range strings.Split(req.Header.Get("Access-Control-Request-Headers"), ",") {
			if strings.EqualFold(strings.TrimSpace(name), headerName) {
				return true
			}
		}
		return false
	}
	return (login && req.Method == http.MethodPost) ||
		strings.TrimSpace(req.Header.Get(headerName)) != ""
}
