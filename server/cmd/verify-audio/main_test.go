package main

import (
	"io"
	"strings"
	"testing"
)

func TestVerify(t *testing.T) {
	const start = `{"Action":"run","Package":"audio","Test":"TestParent"}` + "\n"
	const pass = `{"Action":"pass","Package":"audio","Test":"TestParent"}` + "\n"
	const childRun = `{"Action":"run","Package":"audio","Test":"TestParent/child"}` + "\n"
	const childPass = `{"Action":"pass","Package":"audio","Test":"TestParent/child"}` + "\n"
	const childSkip = `{"Action":"skip","Package":"audio","Test":"TestParent/child"}` + "\n"
	const packagePass = `{"Action":"pass","Package":"audio"}` + "\n"
	const childFail = `{"Action":"fail","Package":"audio","Test":"TestParent/child","Output":"missing fixture"}` + "\n"
	expected := []testID{{"audio", "TestParent"}, {"audio", "TestParent/child"}}

	for _, tc := range []struct {
		name, events, want string
	}{
		{"both passed", start + childRun + childPass + pass + packagePass, ""},
		{"skip with green parent", start + childRun + childSkip + pass + packagePass, "skip audio TestParent/child"},
		{"only parent present", start + pass + packagePass, "required test did not run and pass: audio TestParent/child"},
		{"no tests matched", packagePass, "required test did not run and pass: audio TestParent"},
		{"wrong package", strings.ReplaceAll(start+childRun+childPass+pass, "audio", "other"), "required test did not run and pass"},
		{"pass without run", start + childPass + pass + packagePass, "required test did not run and pass: audio TestParent/child"},
		{"fixture failure", start + childRun + childFail, "fail audio TestParent/child"},
		{"empty stream", "", "required test did not run and pass"},
		{"malformed stream", start + "not JSON", "decode go test event"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := verify(strings.NewReader(tc.events), io.Discard, expected)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want error containing %q", err, tc.want)
			}
		})
	}
	t.Run("empty expected list", func(t *testing.T) {
		if err := verify(strings.NewReader(start+pass+packagePass), io.Discard, nil); err == nil {
			t.Fatal("empty required list was accepted")
		}
	})
}
