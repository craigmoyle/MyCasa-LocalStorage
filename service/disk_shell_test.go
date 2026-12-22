package service

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/IceWhaleTech/CasaOS-Common/utils/logger"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/utils/command"
)

func init() { logger.LogInitConsoleOnly() }

// recorder replaces command.DefaultRunner and records every program the service tries to start.
type recorder struct {
	mu    sync.Mutex
	calls [][]string
	reply func(name string, args []string) ([]byte, error)
}

func (r *recorder) run(_ context.Context, name string, args ...string) ([]byte, error) {
	r.mu.Lock()
	r.calls = append(r.calls, append([]string{name}, args...))
	r.mu.Unlock()
	if r.reply != nil {
		return r.reply(name, args)
	}
	return nil, nil
}

func useRecorder(t *testing.T) *recorder {
	t.Helper()
	r := &recorder{}
	old := command.DefaultRunner
	command.DefaultRunner = r.run
	t.Cleanup(func() { command.DefaultRunner = old })
	return r
}

// The payload must never reach any program, neither as part of a shell string nor as an argument.
func TestMountDiskDoesNotExecuteInjectedDevice(t *testing.T) {
	r := useRecorder(t)
	d := &diskService{}

	_, err := d.MountDisk("/dev/loop9; touch /tmp/pwned", t.TempDir()+"/x")

	if err == nil {
		t.Fatal("expected an error for a hostile device path")
	}
	for _, c := range r.calls {
		if strings.Contains(strings.Join(c, " "), "touch /tmp/pwned") {
			t.Fatalf("injected command reached the executor: %q", c)
		}
	}
}
