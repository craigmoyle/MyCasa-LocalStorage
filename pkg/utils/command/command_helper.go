package command

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Runner runs one external program and returns its stdout. Tests replace DefaultRunner.
type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

// DefaultRunner is the single place that starts external programs.
var DefaultRunner Runner = execRunner

func execRunner(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = minimalEnv
	println(cmd.String())
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return out, ctx.Err()
	}
	if exitErr, ok := err.(*exec.ExitError); ok && len(exitErr.Stderr) > 0 {
		return out, errors.New(strings.TrimSpace(string(exitErr.Stderr)))
	}
	return out, err
}

// minimalEnv is all a child process gets: nothing inherited from the service's environment.
var minimalEnv = []string{"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}

// Run starts name with args as an argument vector (no shell) under a timeout and returns its stdout.
// Use it for every call that carries a value from outside the process.
func Run(timeout time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return DefaultRunner(ctx, name, args...)
}

// OnlyExec runs cmdStr through bash. Only for constant strings: never pass user input.
func OnlyExec(cmdStr string) (string, error) {
	buf, err := DefaultRunner(context.Background(), "/bin/bash", "-c", cmdStr)
	return string(buf), err
}

// ExecResultStr runs cmdStr through bash. Only for constant strings: never pass user input.
func ExecResultStr(cmdStr string) (string, error) {
	buf, err := DefaultRunner(context.Background(), "/bin/bash", "-c", cmdStr)
	return string(buf), err
}

// exec smart
func ExecSmartCTLByPath(path string) []byte {
	//smartctl -i -n standby /dev/sdc  TODO:https://www.ippa.top/956.html
	output, err := Run(6*time.Second, "smartctl", "-a", "-n", "standby", "-j", "--", path)
	if err != nil {
		fmt.Println(string(output))
		return nil
	}
	return output
}

func ExecEnabledSMART(path string) ([]byte, error) {
	return Run(30*time.Second, "smartctl", "-s", "on", "--", path)
}

// 执行 lsblk 命令
func ExecLSBLKByPath(path string) []byte {
	output, err := Run(30*time.Second, "lsblk", "-O", "-J", "-b", "--", path)
	if err != nil {
		fmt.Println("lsblk", err)
		return nil
	}
	return output
}

// 执行 lsblk 命令
func ExecLSBLK() []byte {
	output, err := Run(30*time.Second, "lsblk", "-O", "-J", "-b")
	if err != nil {
		fmt.Println("lsblk", err)
		return nil
	}
	return output
}
