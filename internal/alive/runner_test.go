package alive

import (
	"context"
	"strings"
	"testing"
	"time"
)

const testAttemptSpacing = time.Millisecond

func TestRunnerRetriesUntilExpectedOutputMatches(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Models = []string{"a"}
	cfg.ModelLoopCounts = map[string]int{"a": 3}
	r := Runner{
		Config:         cfg,
		commandBuilder: staticCommand(`n=$(cat tries 2>/dev/null || echo 0); n=$((n+1)); echo "$n" > tries; if [ "$n" -lt 3 ]; then echo NO; else echo OK; fi`),
		Prompts:        []PromptCase{{Input: "Say OK.", Expected: "OK"}},
		attemptSpacing: testAttemptSpacing,
	}

	ch, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	res := <-ch
	if !res.Success {
		t.Fatalf("result failed: %#v", res)
	}
	if res.Attempts != 3 {
		t.Fatalf("attempts = %d, want 3", res.Attempts)
	}
}

func TestRunnerReportsConfiguredAttemptsAfterAllFailures(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Models = []string{"a"}
	cfg.ModelLoopCounts = map[string]int{"a": 2}
	r := Runner{
		Config:         cfg,
		commandBuilder: staticCommand("echo NO"),
		Prompts:        []PromptCase{{Input: "Say OK.", Expected: "OK"}},
		attemptSpacing: testAttemptSpacing,
	}

	ch, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	res := <-ch
	if res.Success {
		t.Fatalf("result succeeded unexpectedly: %#v", res)
	}
	if res.Attempts != 2 {
		t.Fatalf("attempts = %d, want 2", res.Attempts)
	}
}

func TestRunnerZeroLoopCountRetriesUntilSuccess(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Models = []string{"a"}
	cfg.ModelLoopCounts = map[string]int{"a": 0}
	r := Runner{
		Config:         cfg,
		commandBuilder: staticCommand(`n=$(cat tries 2>/dev/null || echo 0); n=$((n+1)); echo "$n" > tries; if [ "$n" -lt 4 ]; then echo NO; else echo OK; fi`),
		Prompts:        []PromptCase{{Input: "Say OK.", Expected: "OK"}},
		attemptSpacing: testAttemptSpacing,
	}

	ch, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	res := <-ch
	if !res.Success {
		t.Fatalf("result failed: %#v", res)
	}
	if res.Attempts != 4 {
		t.Fatalf("attempts = %d, want 4", res.Attempts)
	}
}

func TestRunnerUsesLastErrorLineOnCommandFailure(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Models = []string{"a"}
	r := Runner{
		Config: cfg,
		commandBuilder: staticCommand(strings.Join([]string{
			`printf '%s\n' 'Reading additional input from stdin...'`,
			`printf '%s\n' 'ERROR: first retry failed'`,
			`printf '%s\n' 'ERROR: exceeded retry limit, last status: 429 Too Many Requests'`,
			`exit 1`,
		}, "; ")),
		Prompts: []PromptCase{{Input: "Say OK.", Expected: "OK"}},
	}

	ch, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	res := <-ch
	if res.Success {
		t.Fatalf("result succeeded unexpectedly: %#v", res)
	}
	if res.Error != "ERROR: exceeded retry limit, last status: 429 Too Many Requests" {
		t.Fatalf("error = %q", res.Error)
	}
	if res.ExitCode == nil || *res.ExitCode != 1 {
		t.Fatalf("exit code = %v, want 1", res.ExitCode)
	}
}

func TestRunnerChecksExpectedOutput(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Models = []string{"a"}
	r := Runner{
		Config:         cfg,
		commandBuilder: staticCommand("echo OK"),
		Prompts:        []PromptCase{{Input: "Say OK.", Expected: "OK"}},
	}

	ch, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	res := <-ch
	if !res.Success {
		t.Fatalf("result failed: %#v", res)
	}
	if res.Warning {
		t.Fatalf("successful result must not carry a warning: %#v", res)
	}
}

func TestRunnerAcceptsExpectedOutputIgnoringCase(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Models = []string{"a"}
	cfg.ModelLoopCounts = map[string]int{"a": 3}
	r := Runner{
		Config:         cfg,
		commandBuilder: staticCommand("echo 'Missing. HTTP 404 means “Not Found.”'"),
		Prompts:        []PromptCase{{Input: "HTTP status 404 means found or missing?", Expected: "missing"}},
		attemptSpacing: testAttemptSpacing,
	}

	ch, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	res := <-ch
	if !res.Success || res.Warning || res.Error != "" {
		t.Fatalf("case-only difference must be a success without warnings: %#v", res)
	}
	if res.Attempts != 1 || len(res.AttemptResults) != 1 {
		t.Fatalf("successful match should stop after the first attempt: %#v", res)
	}
	if res.Output != "Missing. HTTP 404 means “Not Found.”" {
		t.Fatalf("output = %q, want the original response preserved", res.Output)
	}
}

func TestOutputContainsExpected(t *testing.T) {
	tests := []struct {
		name     string
		output   string
		expected string
		want     bool
	}{
		{name: "exact", output: "missing", expected: "missing", want: true},
		{name: "capitalized response", output: "Missing", expected: "missing", want: true},
		{name: "uppercase response", output: "MISSING", expected: "missing", want: true},
		{name: "uppercase expected", output: "missing", expected: "MISSING", want: true},
		{name: "mixed case substring", output: "The answer is MiSsInG.", expected: "mIsSiNg", want: true},
		{name: "multiline with whitespace", output: "Result:\n  MISSING.\n", expected: " missing \n", want: true},
		{name: "numeric substring", output: "Level 2 (H2).", expected: "2", want: true},
		{name: "missing keyword", output: "Found", expected: "missing", want: false},
		{name: "partial keyword", output: "Miss", expected: "missing", want: false},
		{name: "empty response", expected: "missing", want: false},
		{name: "empty expected", output: "anything", want: true},
		{name: "whitespace expected", expected: " \n\t", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := outputContainsExpected(tt.output, tt.expected); got != tt.want {
				t.Fatalf("outputContainsExpected(%q, %q) = %t, want %t", tt.output, tt.expected, got, tt.want)
			}
		})
	}
}

func TestRunnerFailsWhenExpectedOutputIsMissing(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Models = []string{"a"}
	r := Runner{
		Config:         cfg,
		commandBuilder: staticCommand("echo NO"),
		Prompts:        []PromptCase{{Input: "Say OK.", Expected: "OK"}},
	}

	ch, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	res := <-ch
	if res.Success {
		t.Fatalf("result succeeded unexpectedly: %#v", res)
	}
	if !strings.Contains(res.Error, "expected output") {
		t.Fatalf("error %q does not explain expected-output mismatch", res.Error)
	}
	if !res.Warning {
		t.Fatalf("expected-output mismatch should be reported as a warning: %#v", res)
	}
	if res.Prompt != "Say OK." {
		t.Fatalf("prompt = %q, want the actual prompt for review", res.Prompt)
	}
	if res.Output != "NO" {
		t.Fatalf("output = %q, want the actual response for review", res.Output)
	}
}

func TestRunnerDoesNotMarkTransportFailuresAsWarnings(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Models = []string{"a"}
	r := Runner{
		Config:         cfg,
		commandBuilder: staticCommand("echo 'ERROR: 429 Too Many Requests'; exit 1"),
		Prompts:        []PromptCase{{Input: "Say OK.", Expected: "OK"}},
	}

	ch, err := r.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	res := <-ch
	if res.Success {
		t.Fatalf("result succeeded unexpectedly: %#v", res)
	}
	if res.Warning {
		t.Fatalf("transport failure must stay a hard failure: %#v", res)
	}
}

func TestRunnerEmitsAttemptEventsBeforeFinalResult(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Models = []string{"a"}
	cfg.ModelLoopCounts = map[string]int{"a": 2}
	r := Runner{
		Config:         cfg,
		commandBuilder: staticCommand(`n=$(cat tries 2>/dev/null || echo 0); n=$((n+1)); echo "$n" > tries; if [ "$n" -lt 2 ]; then echo NO; else echo OK; fi`),
		Prompts:        []PromptCase{{Input: "Say OK.", Expected: "OK"}},
		attemptSpacing: testAttemptSpacing,
	}

	events, err := r.RunEvents(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var got []Event
	for event := range events {
		got = append(got, event)
	}
	if len(got) != 3 {
		t.Fatalf("event count = %d, want 3: %#v", len(got), got)
	}
	if got[0].Type != EventAttempt || got[0].Result.Attempts != 1 || got[0].Result.Success {
		t.Fatalf("first event = %#v, want failed attempt 1", got[0])
	}
	if got[1].Type != EventAttempt || got[1].Result.Attempts != 2 || !got[1].Result.Success {
		t.Fatalf("second event = %#v, want successful attempt 2", got[1])
	}
	if got[2].Type != EventResult || got[2].Result.Attempts != 2 || len(got[2].Result.AttemptResults) != 2 {
		t.Fatalf("final event = %#v, want aggregate result with two attempts", got[2])
	}
}

func TestRunnerAttemptDurationsArePerAttempt(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Models = []string{"a"}
	cfg.ModelLoopCounts = map[string]int{"a": 2}
	r := Runner{
		Config: cfg,
		commandBuilder: staticCommand(`n=$(cat tries 2>/dev/null || echo 0); n=$((n+1)); echo "$n" > tries; ` +
			`if [ "$n" -eq 1 ]; then sleep 1; echo NO; else echo OK; fi`),
		Prompts:        []PromptCase{{Input: "Say OK.", Expected: "OK"}},
		attemptSpacing: testAttemptSpacing,
	}

	events, err := r.RunEvents(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var attempts []Result
	for event := range events {
		if event.Type == EventAttempt {
			attempts = append(attempts, event.Result)
		}
	}
	if len(attempts) != 2 {
		t.Fatalf("attempt count = %d, want 2: %#v", len(attempts), attempts)
	}
	if attempts[0].DurationMS < 800 {
		t.Fatalf("first attempt duration = %dms, want at least 800ms", attempts[0].DurationMS)
	}
	if attempts[1].DurationMS >= attempts[0].DurationMS {
		t.Fatalf("second attempt duration = %dms, want per-attempt duration shorter than first attempt %dms", attempts[1].DurationMS, attempts[0].DurationMS)
	}
}

func TestRunnerSpacesRepeatedAttemptsForOneModelBySendTime(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Models = []string{"a"}
	cfg.ModelLoopCounts = map[string]int{"a": 2}
	cfg.BatchMinIntervalSeconds = 1
	spacing := time.Second
	r := Runner{
		Config:         cfg,
		commandBuilder: staticCommand("echo NO"),
		Prompts:        []PromptCase{{Input: "Say OK.", Expected: "OK"}},
	}

	events, err := r.RunEvents(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var attempts []Result
	for event := range events {
		if event.Type == EventAttempt {
			attempts = append(attempts, event.Result)
		}
	}
	if len(attempts) != 2 {
		t.Fatalf("attempt count = %d, want 2: %#v", len(attempts), attempts)
	}
	if got := attempts[1].AttemptStarted.Sub(attempts[0].AttemptStarted); got < spacing {
		t.Fatalf("attempt send spacing for one model = %s, want at least %s", got, spacing)
	}
}

func TestRunnerPerModelAttemptSpacingConfiguration(t *testing.T) {
	cfg := DefaultConfig()
	cfg.BatchMinIntervalSeconds = 5
	if got := (Runner{Config: cfg}).modelAttemptSpacing(); got != 5*time.Second {
		t.Fatalf("per-model spacing = %s, want 5s", got)
	}
	if got := (Runner{Config: cfg, attemptSpacing: 80 * time.Millisecond}).modelAttemptSpacing(); got != 80*time.Millisecond {
		t.Fatalf("test spacing override = %s", got)
	}
	cfg.BatchMinIntervalSeconds = 0
	if got := (Runner{Config: cfg}).modelAttemptSpacing(); got != 0 {
		t.Fatalf("disabled per-model spacing = %s, want 0", got)
	}
}

func TestRunnerCancelDuringAttemptSpacingDoesNotStartNextAttempt(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Models = []string{"a"}
	cfg.ModelLoopCounts = map[string]int{"a": 2}
	r := Runner{
		Config:         cfg,
		commandBuilder: staticCommand("echo NO"),
		Prompts:        []PromptCase{{Input: "Say OK.", Expected: "OK"}},
		attemptSpacing: time.Second,
	}

	ctx, cancel := context.WithCancel(context.Background())
	events, err := r.RunEvents(ctx)
	if err != nil {
		t.Fatal(err)
	}
	first := <-events
	if first.Type != EventAttempt || first.Result.Attempts != 1 {
		t.Fatalf("first event = %#v, want attempt 1", first)
	}
	cancel()

	var rest []Event
	for event := range events {
		rest = append(rest, event)
	}
	if len(rest) != 1 {
		t.Fatalf("remaining event count = %d, want 1: %#v", len(rest), rest)
	}
	if rest[0].Type != EventResult || rest[0].Result.Attempts != 1 || rest[0].Result.Error != context.Canceled.Error() {
		t.Fatalf("final event = %#v, want canceled result without attempt 2", rest[0])
	}
}

func TestRunnerCancelStopsAfterCurrentAttempt(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Models = []string{"a"}
	cfg.ModelLoopCounts = map[string]int{"a": 3}
	cfg.TimeoutSeconds = 10
	r := Runner{
		Config:         cfg,
		commandBuilder: staticCommand("sleep 5"),
		Prompts:        []PromptCase{{Input: "Say OK.", Expected: "OK"}},
	}

	ctx, cancel := context.WithCancel(context.Background())
	timer := time.AfterFunc(50*time.Millisecond, cancel)
	defer timer.Stop()

	events, err := r.RunEvents(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var got []Event
	for event := range events {
		got = append(got, event)
	}
	if len(got) != 2 {
		t.Fatalf("event count = %d, want 2: %#v", len(got), got)
	}
	if got[0].Type != EventAttempt || got[0].Result.Attempts != 1 || got[0].Result.Error != context.Canceled.Error() {
		t.Fatalf("attempt event = %#v, want canceled attempt 1", got[0])
	}
	if got[1].Type != EventResult || got[1].Result.Attempts != 1 || len(got[1].Result.AttemptResults) != 1 {
		t.Fatalf("final event = %#v, want one canceled attempt", got[1])
	}
}

func staticCommand(command string) func(string, PromptCase) string {
	return func(string, PromptCase) string { return command }
}
