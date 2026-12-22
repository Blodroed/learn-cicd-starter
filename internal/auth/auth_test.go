package auth

import (
	"net/http"
	"testing"
)

func TestGetApiKey(t *testing.T) {
	h := http.Header{"Authorization": []string{"ApiKey santa-clause"}}

	got, err := GetAPIKey(h)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := "santa-clause"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
