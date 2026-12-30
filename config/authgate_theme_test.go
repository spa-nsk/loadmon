package config

import "testing"

func TestAuthGateThemeMode(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"", AuthGateThemeMatrix},
		{"matrix", AuthGateThemeMatrix},
		{"MATRIX", AuthGateThemeMatrix},
		{"winter", AuthGateThemeWinter},
		{" Winter ", AuthGateThemeWinter},
		{"snow", AuthGateThemeMatrix},
	}
	for _, c := range cases {
		got := (&JsonConfig{AuthGateTheme: c.in}).AuthGateThemeMode()
		if got != c.want {
			t.Errorf("AuthGateTheme %q: got %q, want %q", c.in, got, c.want)
		}
	}
	if (*JsonConfig)(nil).AuthGateThemeMode() != AuthGateThemeMatrix {
		t.Fatal("nil config must keep matrix")
	}
}
