package auth

import "testing"

func TestClientCookieMaxAge(t *testing.T) {
	for _, tt := range []struct {
		name string
		seconds uint
		want int
	}{
		{"legacy", 0, CookieMaxAge},
		{"short-policy", 3600, 3600},
		{"long-policy", 180 * 24 * 60 * 60, 180 * 24 * 60 * 60},
		{"overflow", ^uint(0), CookieMaxAge},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := clientCookieMaxAge(tt.seconds); got != tt.want {
				t.Fatalf("cookie max age = %d; want %d", got, tt.want)
			}
		})
	}
}
