package api

import (
	"testing"

	"github.com/gigabytegrove/monita/auth"
	"github.com/gigabytegrove/monita/security"
)

func TestChannelTokenRecovery(t *testing.T) {
	public, private := auth.GenerateApplicationToken()
	otherPublic, otherPrivate := auth.GenerateApplicationToken()

	cases := []struct {
		name      string
		stored    string
		candidate string
		want      bool
	}{
		{"matching", public, private, true},
		{"different channel", public, otherPrivate, false},
		{"public key", public, public, false},
		{"other public key", public, otherPublic, false},
		{"empty", public, "", false},
		{"malformed", public, "gtfya.invalid", false},
		{"legacy", "legacy-token", "legacy-token", true},
		{"wrong legacy", "legacy-token", "wrong-token", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := channelTokenMatches(tc.stored, tc.candidate); got != tc.want {
				t.Fatalf("match = %v, want %v", got, tc.want)
			}
		})
	}

	store := security.NewTestSecretStore()
	handler := ApplicationAPI{Secrets: store}

	encrypted, err := handler.encryptChannelToken(private)
	if err != nil {
		t.Fatal(err)
	}
	if encrypted == private || encrypted == "" {
		t.Fatal("private token was not encrypted")
	}

	recovered, err := store.Decrypt(encrypted)
	if err != nil || recovered != private {
		t.Fatal("encrypted token recovery failed")
	}

	if !channelTokenMatches(public, recovered) {
		t.Fatal("recovered token does not match channel")
	}
}
