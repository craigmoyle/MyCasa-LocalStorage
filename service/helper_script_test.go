package service

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Runs the real do_mount with stub lsblk/blkid/mount to prove that device and mount point are only ever
// data: nothing is evaluated, split or taken for an option.
func TestHelperScriptDoMountTreatsArgumentsAsData(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	stub := func(name, body string) {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/bash\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	stub("lsblk", "exit 0")
	stub("blkid", `echo ext4`)
	stub("mount", `printf '%s\n' "$@" > "$STUB_OUT"`)

	cases := []struct{ dev, mp string }{
		{"/dev/sdc1; touch " + dir + "/pwned1", dir + "/ok"},
		{"/dev/sdc1", dir + "/x$(touch " + dir + "/pwned2)"},
		{"/dev/sdc1", dir + "/x;touch " + dir + "/pwned3"},
		{"/dev/sdc1", dir + "/x`touch " + dir + "/pwned4`"},
		{"/dev/sdc1", dir + "/-rf *"},
	}
	for _, c := range cases {
		out := filepath.Join(dir, "mount.args")
		cmd := exec.Command("/bin/bash", "-c", mountScript, "bash", "../build/sysroot/usr/share/casaos/shell/local-storage-helper.sh", c.dev, c.mp)
		cmd.Env = []string{"PATH=" + bin + ":/usr/bin:/bin", "STUB_OUT=" + out}
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("do_mount(%q, %q): %v\n%s", c.dev, c.mp, err, b)
		}

		args, err := os.ReadFile(out)
		if err != nil {
			t.Fatalf("mount was not called: %v", err)
		}
		want := "-o\nnoatime\n--\n" + c.dev + "\n" + c.mp + "\n"
		if string(args) != want {
			t.Errorf("mount argv = %q, want %q", args, want)
		}
		if err := os.RemoveAll(c.mp); err != nil {
			t.Fatal(err)
		}
	}

	if m, _ := filepath.Glob(filepath.Join(dir, "pwned*")); len(m) != 0 {
		t.Fatalf("injected commands ran: %v", m)
	}
}
