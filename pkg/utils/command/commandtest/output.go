package commandtest

import (
	"os"
	"os/exec"
	"testing"
)

// Output runs f in a child copy of the test and returns everything it printed, including what println and
// the logger write straight to the file descriptors, i.e. what would reach the journal.
func Output(t *testing.T, f func()) string {
	t.Helper()
	const env = "COMMANDTEST_CHILD"
	if os.Getenv(env) != "" {
		f()
		os.Exit(0)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
	cmd.Env = append(os.Environ(), env+"=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child: %v: %s", err, out)
	}
	return string(out)
}
