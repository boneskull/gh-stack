package prompt

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"charm.land/huh/v2"
)

func TestInputWithSkipForm(t *testing.T) {
	for _, tt := range []struct {
		name    string
		keys    string
		want    string
		wantErr error
	}{
		{name: "default", keys: "\r", want: "Title"},
		{name: "edited", keys: "\x01New \r", want: "New Title"},
		{name: "escape", keys: "\x1b", wantErr: huh.ErrUserAborted},
		{name: "ctrl+c", keys: "\x03", wantErr: huh.ErrUserAborted},
	} {
		t.Run(tt.name, func(t *testing.T) {
			value := "Title"
			err := newInputWithSkipForm("PR title", "Press ESC to skip", &value).
				WithInput(strings.NewReader(tt.keys)).
				WithAccessible(false).
				WithOutput(io.Discard).
				WithTimeout(3 * time.Second).
				Run()
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got error %v, want %v", err, tt.wantErr)
			}
			if err == nil && value != tt.want {
				t.Errorf("got title %q, want %q", value, tt.want)
			}
		})
	}
}

func TestInputWithSkipNonInteractive(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	w.Close()
	defer r.Close()
	stdin := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = stdin }()

	value, skipped, err := InputWithSkip("PR title", "", "Title")
	if err != nil || skipped || value != "Title" {
		t.Fatalf("got (%q, %t, %v), want (Title, false, nil)", value, skipped, err)
	}
}
