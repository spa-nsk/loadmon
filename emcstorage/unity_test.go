package emcstorage

import "testing"

func TestEncodeCredentialsAndURL(t *testing.T) {
	if got := EncodeCredentials("user", "pass"); got != "dXNlcjpwYXNz" {
		t.Fatalf("EncodeCredentials=%q", got)
	}
	if got := URL("unity.local", "/rest/v1"); got != "https://unity.local/rest/v1" {
		t.Fatalf("URL=%q", got)
	}
}

func TestNewSessionValidatesCredentials(t *testing.T) {
	if _, err := NewSession("", false, "", ""); err == nil {
		t.Fatal("ожидалась ошибка при пустых параметрах")
	}
}
