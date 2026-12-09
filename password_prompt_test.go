// Local addition, 2026-12-08: Regression tests for fallback prompt changes.
// Use of this source code is governed by the Apache License, Version 2.0
// that can be found in the LICENSE file.

package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/foxcpp/go-assuan/pinentry"
)

func TestPasswordPrompt(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response string
		setError bool
		wantErr  bool
	}{
		{name: "success", response: "echo 'D test%25+secret'; echo OK"},
		{name: "cancel", response: "echo 'ERR 83886179 Operation cancelled <Pinentry>'", wantErr: true},
		{name: "configuration error", setError: true, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			commands := filepath.Join(dir, "commands")
			for key, value := range map[string]string{"PATH": dir, "PINENTRY_TEST_COMMANDS": commands} {
				old, existed := os.LookupEnv(key)
				if err := os.Setenv(key, value); err != nil {
					t.Fatal(err)
				}
				defer func(key, old string, existed bool) {
					if existed {
						_ = os.Setenv(key, old)
					} else {
						_ = os.Unsetenv(key)
					}
				}(key, old, existed)
			}
			// The system default is deliberately unusable: use pinentry-mac directly.
			gpgconf := "#!/bin/sh" + "\n" + "echo 'pinentry:Passphrase Entry:/usr/bin/false'"
			if err := ioutil.WriteFile(filepath.Join(dir, "gpgconf"), []byte(gpgconf), 0700); err != nil {
				t.Fatal(err)
			}
			setResponse := "echo OK"
			if tc.setError {
				setResponse = "echo 'ERR 83886179 Invalid setting <Pinentry>'"
			}
			script := fmt.Sprintf(`#!/bin/sh
echo OK
while IFS= read -r line; do
    echo "$line" >> "$PINENTRY_TEST_COMMANDS"
    case "$line" in
        GETPIN) %s ;;
        BYE) echo OK; exit 0 ;;
        *) %s ;;
    esac
done
`, tc.response, setResponse)
			if err := ioutil.WriteFile(filepath.Join(dir, "pinentry-mac"), []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			pin, err := passwordPrompt(pinentry.Settings{
				Desc:         "First line" + "\n" + "100%",
				KeyInfo:      "n/test-key",
				RepeatPrompt: "Repeat PIN",
				RepeatError:  "Mismatch",
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantErr {
				if len(pin) != 0 {
					t.Fatal("failed prompt returned a PIN")
				}
				return
			}
			if string(pin) != "test%+secret" {
				t.Fatal("PIN was not decoded correctly")
			}
			data, err := ioutil.ReadFile(commands)
			if err != nil {
				t.Fatal(err)
			}
			for _, command := range []string{
				"SETTITLE pinentry-touchid PIN Prompt",
				"SETDESC First line%0A100%25",
				"SETKEYINFO n/test-key",
				"SETPROMPT PIN",
				"SETREPEAT Repeat PIN",
				"SETREPEATERROR Mismatch",
			} {
				if !strings.Contains(string(data), command+"\n") {
					t.Errorf("missing command %q", command)
				}
			}
		})
	}
}
