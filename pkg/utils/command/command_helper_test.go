package command_test

import (
	"strings"
	"testing"
	"time"

	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/utils/command"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/utils/command/commandtest"
)

func TestRunUsesMinimalEnvironment(t *testing.T) {
	t.Setenv("SECRET_FOR_TEST", "leak")

	out, err := command.Run(5*time.Second, "env")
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
	out, err := command.Run(5*time.Second, "echo", "--", "a; touch /tmp/should-not-exist $(id) `id`")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(out)); got != "-- a; touch /tmp/should-not-exist $(id) `id`" {
		t.Fatalf("argument was interpreted: %q", got)
	}
}

func TestRunTimeout(t *testing.T) {
	start := time.Now()
	if _, err := command.Run(200*time.Millisecond, "sleep", "10"); err == nil {
		t.Fatal("expected a timeout error")
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("timeout was not enforced")
	}
}

// arguments can hold passwords (mount options), so they must not reach the journal.
func TestRunPrintsNoArguments(t *testing.T) {
	out := commandtest.Output(t, func() {
		if _, err := command.Run(5*time.Second, "true", "-o", "password=S3CR3T"); err != nil {
			panic(err)
		}
	})
	if strings.Contains(out, "S3CR3T") {
		t.Fatalf("arguments printed: %s", out)
	}
}
