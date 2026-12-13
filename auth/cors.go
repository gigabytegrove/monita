package auth

import (
	"strings"
	"time"

	"github.com/gigabytegrove/monita/config"
	"github.com/gin-contrib/cors"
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
	// The signed first-party Chrome companion uses explicit signed headers, not
	// cross-origin cookies. Honor any administrator-supplied origin policy.
	defaultChromeOrigin := len(compiledOrigins) == 0 &&
		headerIgnoreCase(conf, "access-control-allow-origin") == ""
	if defaultChromeOrigin {
		if len(corsConf.AllowMethods) == 0 {
			corsConf.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
		}
		if len(corsConf.AllowHeaders) == 0 {
			corsConf.AllowHeaders = []string{"Authorization", "Content-Type", "X-Monita-Key", "X-Monita-MFA-Code"}
		}
	}
	corsConf.AllowOriginFunc = func(origin string) bool {
		origin = strings.ToLower(origin)
		return (defaultChromeOrigin && origin == "chrome-extension://kifddkgbegpooapiehbbjabbgcmknnpe") ||
			config.MatchesFully(compiledOrigins, origin)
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
