package service

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteBase64MailPartWrapsLines(t *testing.T) {
	var output bytes.Buffer
	if err := writeBase64MailPart(&output, bytes.Repeat([]byte("a"), 120)); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(output.String()), "\r\n") {
		if len(line) > 76 {
			t.Fatalf("base64 line exceeds 76 characters: %d", len(line))
		}
	}
}
