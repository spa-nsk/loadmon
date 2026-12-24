package lenovostorage

import "testing"

func TestEncodeCredentials(t *testing.T) {
	if got := EncodeCredentials("user", "pass"); got != "dXNlcjpwYXNz" {
		t.Fatalf("EncodeCredentials=%q", got)
	}
}

func TestURL(t *testing.T) {
	if got := URL("10.0.0.1", "/rest/v1"); got != "https://10.0.0.1/rest/v1" {
		t.Fatalf("URL=%q", got)
	}
}

func TestNewSessionValidatesCredentials(t *testing.T) {
	if _, err := NewSession("", false, "", ""); err == nil {
		t.Fatal("ожидалась ошибка при пустых параметрах")
	}
}
