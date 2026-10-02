package service

import "testing"

func TestNormalizeShortcut(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "alt+t", want: "Alt+T"},
		{input: "Shift + ctrl + y", want: "Ctrl+Shift+Y"},
		{input: "meta+F2", want: "Meta+F2"},
	}
	for _, test := range tests {
		got, err := normalizeShortcut(test.input)
		if err != nil || got != test.want {
			t.Fatalf("normalize %q: got %q err=%v, want %q", test.input, got, err, test.want)
		}
	}
}

func TestNormalizeShortcutRejectsUnsafeBindings(t *testing.T) {
	for _, input := range []string{
		"T", "Shift+T", "Ctrl+A", "Ctrl+V", "Ctrl+W", "Ctrl+R", "Ctrl+Shift+Z",
		"Alt+F4", "Meta+T", "Meta+V", "Meta+Shift+Z", "Ctrl+Alt",
	} {
		if _, err := normalizeShortcut(input); err == nil {
			t.Fatalf("expected %q to be rejected", input)
		}
	}
}
