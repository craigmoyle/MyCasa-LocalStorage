// Package commandtest lets tests observe and fake every external program the service starts.
package commandtest

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/IceWhaleTech/CasaOS-LocalStorage/model"
	"github.com/IceWhaleTech/CasaOS-LocalStorage/pkg/utils/command"
)

// Recorder replaces command.DefaultRunner for the duration of a test.
type Recorder struct {
	mu    sync.Mutex
	calls [][]string
	// Reply answers a call; nil means success with no output.
	Reply func(name string, args []string) ([]byte, error)
}

// Install swaps in a Recorder and restores the real runner when the test ends.
func Install(t testing.TB) *Recorder {
	t.Helper()
	r := &Recorder{}
	old := command.DefaultRunner
	command.DefaultRunner = r.run
	t.Cleanup(func() { command.DefaultRunner = old })
	return r
}

func (r *Recorder) run(_ context.Context, name string, args ...string) ([]byte, error) {
	r.mu.Lock()
	r.calls = append(r.calls, append([]string{name}, args...))
	r.mu.Unlock()
	if r.Reply != nil {
		return r.Reply(name, args)
	}
	return nil, nil
}

// Calls returns every call so far, each as [name, args...].
func (r *Recorder) Calls() [][]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([][]string(nil), r.calls...)
}

// Find returns the calls whose program is name (base name compared as a whole, e.g. "mkfs.ext4").
func (r *Recorder) Find(name string) [][]string {
	var out [][]string
	for _, c := range r.Calls() {
		if c[0] == name {
			out = append(out, c)
		}
	}
	return out
}

// Mutating returns every call that is not a read-only lsblk/smartctl query.
func (r *Recorder) Mutating() [][]string {
	var out [][]string
	for _, c := range r.Calls() {
		if c[0] != "lsblk" && c[0] != "smartctl" {
			out = append(out, c)
		}
	}
	return out
}

// Contains reports whether needle appears anywhere in any call.
func (r *Recorder) Contains(needle string) bool {
	for _, c := range r.Calls() {
		if strings.Contains(strings.Join(c, "\x00"), needle) {
			return true
		}
	}
	return false
}

// Lsblk renders devices the way `lsblk -O -J -b` does.
func Lsblk(devices ...model.LSBLKModel) []byte {
	b, err := json.Marshal(map[string]any{"blockdevices": devices})
	if err != nil {
		panic(err)
	}
	return b
}
