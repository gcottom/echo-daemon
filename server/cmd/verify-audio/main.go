// verify-audio runs the real audio regressions and rejects missing or skipped cases.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
)

const (
	module     = "github.com/gcottom/echodaemon/"
	tagM4A     = "TestTagTrackM4A"
	tagInvalid = "TestTagTrackInvalidMedia"
	roundTrip  = "TestLocalAudioRoundTrip"
	timing     = "TestConvertDropsFiveSecondTimestampHole"
)

type testID struct {
	Package string
	Name    string
}

var required = []testID{
	{module + "services/meta", tagM4A},
	{module + "services/meta", tagM4A + "/cover.png"},
	{module + "services/meta", tagM4A + "/missing.png"},
	{module + "services/meta", tagM4A + "/fragmented_write_rejected"},
	{module + "services/meta", tagInvalid},
	{module + "services/downloader", roundTrip},
	{module + "internal", timing},
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Audio verification failed: %s\n", err)
		os.Exit(1)
	}
	fmt.Printf("Audio verification passed: %d required test cases passed without skips.\n", len(required))
}

func run() error {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return fmt.Errorf("FFmpeg with AAC and MP3 encoding must be on PATH: %w", err)
	}
	cmd := exec.Command("go", "test", "-json", "-count=1", "-timeout=2m",
		"-run", "^("+tagM4A+"|"+tagInvalid+"|"+roundTrip+"|"+timing+")$",
		"./services/meta", "./services/downloader", "./internal")
	cmd.Stderr = os.Stderr
	events, runErr := cmd.StdoutPipe()
	if runErr != nil {
		return runErr
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	verifyErr := verify(events, os.Stdout, required)
	// Drain remaining events if the stream was malformed before waiting on go.
	_, _ = io.Copy(io.Discard, events)
	if err := cmd.Wait(); err != nil {
		runErr = fmt.Errorf("go test: %w", err)
	}
	return errors.Join(verifyErr, runErr)
}

func verify(events io.Reader, output io.Writer, expected []testID) error {
	if len(expected) == 0 {
		return errors.New("no required audio test cases configured")
	}
	type event struct {
		Package string
		Test    string
		Action  string
		Output  string
	}
	started := make(map[testID]bool)
	passed := make(map[testID]bool)
	var issues []error
	decoder := json.NewDecoder(events)
	for {
		var e event
		if err := decoder.Decode(&e); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return fmt.Errorf("decode go test event: %w", err)
		}
		id := testID{e.Package, e.Test}
		switch e.Action {
		case "output", "build-output":
			_, _ = io.WriteString(output, e.Output)
		case "run":
			started[id] = true
		case "pass":
			if started[id] && e.Test != "" {
				passed[id] = true
			}
		case "skip", "fail", "build-fail":
			issues = append(issues, fmt.Errorf("%s %s %s", e.Action, e.Package, e.Test))
		}
	}
	for _, id := range expected {
		if !passed[id] {
			issues = append(issues, fmt.Errorf("required test did not run and pass: %s %s", id.Package, id.Name))
		}
	}
	return errors.Join(issues...)
}
