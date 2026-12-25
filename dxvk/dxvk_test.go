package dxvk

import "testing"

func TestParseVersion(t *testing.T) {
	tests := []struct {
		name string
		data string
		want string
	}{
		{"tag", "abc\x00Game: \x00DXVK: \x00v3.2\x00Build: \x00", "3.2"},
		{"no v prefix", "abc\x00Game: \x00DXVK: \x003.2.1\x00Build: \x00", "3.2.1"},
		{"sarek", "Game: \x00DXVK-Sarek: \x00v1.15.0\x00", "Sarek-1.15.0"},
		{"not dxvk", "abc\x00", ""},
		{"cut off", "Game: \x00DXVK: \x00v3.2", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseVersion([]byte(tt.data)); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
