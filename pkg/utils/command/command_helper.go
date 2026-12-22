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
	println(cmd.String())
	out, err := cmd.Output()
	if exitErr, ok := err.(*exec.ExitError); ok && len(exitErr.Stderr) > 0 {
		return out, errors.New(strings.TrimSpace(string(exitErr.Stderr)))
	}
	return out, err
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
	timeout := 6
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()
	//smartctl -i -n standby /dev/sdc  TODO:https://www.ippa.top/956.html
	cmd := exec.CommandContext(ctx, "smartctl", "-a", "-n", "standby", path, "-j")
	println(cmd.String())

	output, err := cmd.Output()
	if err != nil {
		fmt.Println(string(output))
		return nil
	}
	return output
}

func ExecEnabledSMART(path string) ([]byte, error) {
	return exec.Command("smartctl", "-s", "on", path).CombinedOutput()
}

// 执行 lsblk 命令
func ExecLSBLKByPath(path string) []byte {
	output, err := exec.Command("lsblk", path, "-O", "-J", "-b").Output()
	if err != nil {
		fmt.Println("lsblk", err)
		return nil
	}
	return output
}

// 执行 lsblk 命令
func ExecLSBLK() []byte {
	output, err := exec.Command("lsblk", "-O", "-J", "-b").Output()
	if err != nil {
		fmt.Println("lsblk", err)
		return nil
	}
	return output
}
