package auth

import "net/http"

// CookieMaxAge is the lifetime of the session cookie in seconds (7 days).
const CookieMaxAge = 7 * 24 * 60 * 60

const CookieName = "monita-client-token"

func setCookie(w http.ResponseWriter, name, token string, maxAge int, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		Secure:   secure,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}

func SetCookie(w http.ResponseWriter, token string, maxAge int, secure bool) {
	setCookie(w, CookieName, token, maxAge, secure)
}

// clientCookieMaxAge keeps browser renewal consistent with a client's inactivity policy.
// Legacy clients with no inactivity expiration use the bounded default cookie lifetime.
func clientCookieMaxAge(inactivitySeconds uint) int {
	if inactivitySeconds == 0 {
		return CookieMaxAge
	}
	// Avoid overflow when converting potentially imported client settings to int.
	maxInt := uint(^uint(0) >> 1)
	if inactivitySeconds > maxInt {
		return CookieMaxAge
	}
	return int(inactivitySeconds)
}
