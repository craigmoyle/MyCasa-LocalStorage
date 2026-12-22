package command

import (
	"strings"
	"testing"
	"time"
)

func TestRunUsesMinimalEnvironment(t *testing.T) {
	t.Setenv("SECRET_FOR_TEST", "leak")

	out, err := Run(5*time.Second, "env")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "SECRET_FOR_TEST") {
		t.Fatalf("child inherited the service environment: %s", out)
	}
	if !strings.Contains(string(out), "PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin") {
		t.Fatalf("missing explicit PATH: %s", out)
	}
}

func TestRunDoesNotInterpretArguments(t *testing.T) {
	out, err := Run(5*time.Second, "echo", "--", "a; touch /tmp/should-not-exist $(id) `id`")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(out)); got != "-- a; touch /tmp/should-not-exist $(id) `id`" {
		t.Fatalf("argument was interpreted: %q", got)
	}
}

func TestRunTimeout(t *testing.T) {
	start := time.Now()
	if _, err := Run(200*time.Millisecond, "sleep", "10"); err == nil {
		t.Fatal("expected a timeout error")
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("timeout was not enforced")
	}
}
