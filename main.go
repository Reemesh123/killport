package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

const usage = "usage: killport [--dry-run] <port>"

type config struct {
	port   int
	dryRun bool
}

func validatePort(s string) (int, error) {
	p, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid port %q: not a number", s)
	}
	if p < 1 || p > 65535 {
		return 0, fmt.Errorf("invalid port %d: must be between 1 and 65535", p)
	}
	return p, nil
}

// Flags and the port can appear in any order.
func parseArgs(args []string) (config, error) {
	var cfg config
	portSet := false
	for _, a := range args {
		if a == "--dry-run" {
			cfg.dryRun = true
			continue
		}
		if strings.HasPrefix(a, "-") {
			return cfg, fmt.Errorf("unknown flag: %s", a)
		}
		if portSet {
			return cfg, fmt.Errorf("unexpected argument: %s", a)
		}
		p, err := validatePort(a)
		if err != nil {
			return cfg, err
		}
		cfg.port, portSet = p, true
	}
	if !portSet {
		return cfg, fmt.Errorf("port is required")
	}
	return cfg, nil
}

func unique(items []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, it := range items {
		if !seen[it] {
			seen[it] = true
			out = append(out, it)
		}
	}
	return out
}

// Expected line: TCP  0.0.0.0:3000  0.0.0.0:0  LISTENING  1234
func parseNetstat(out string, port int) []string {
	suffix := ":" + strconv.Itoa(port)
	var pids []string
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) >= 5 && strings.EqualFold(f[0], "TCP") &&
			f[3] == "LISTENING" && strings.HasSuffix(f[1], suffix) {
			pids = append(pids, f[4])
		}
	}
	return unique(pids)
}

func findPIDs(port int) ([]string, error) {
	if runtime.GOOS == "windows" {
		out, err := exec.Command("netstat", "-ano").Output()
		if err != nil {
			return nil, fmt.Errorf("netstat failed: %w", err)
		}
		return parseNetstat(string(out), port), nil
	}

	out, err := exec.Command("lsof", "-t", "-iTCP:"+strconv.Itoa(port), "-sTCP:LISTEN").Output()
	if err != nil {
		// lsof exits with code 1 when nothing matches
		if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 && len(out) == 0 {
			return nil, nil
		}
		return nil, fmt.Errorf("lsof failed (is it installed?): %w", err)
	}
	return unique(strings.Fields(string(out))), nil
}

func processName(pid string) string {
	if runtime.GOOS == "windows" {
		out, err := exec.Command("tasklist", "/FI", "PID eq "+pid, "/FO", "CSV", "/NH").Output()
		line := strings.TrimSpace(string(out))
		if err != nil || !strings.HasPrefix(line, "\"") {
			return "unknown"
		}
		return strings.Trim(strings.SplitN(line, "\",\"", 2)[0], "\"")
	}

	out, err := exec.Command("ps", "-p", pid, "-o", "comm=").Output()
	name := strings.TrimSpace(string(out))
	if err != nil || name == "" {
		return "unknown"
	}
	return name
}

func killPID(pid string) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("taskkill", "/PID", pid, "/F")
	} else {
		cmd = exec.Command("kill", "-9", pid)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func run(args []string) int {
	cfg, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n%s\n", err, usage)
		return 2
	}

	pids, err := findPIDs(cfg.port)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}
	if len(pids) == 0 {
		fmt.Printf("no process is listening on port %d\n", cfg.port)
		return 0
	}

	code := 0
	for _, pid := range pids {
		name := processName(pid)
		if cfg.dryRun {
			fmt.Printf("[dry-run] would kill PID %s (%s) on port %d\n", pid, name, cfg.port)
			continue
		}
		if err := killPID(pid); err != nil {
			fmt.Fprintf(os.Stderr, "failed to kill PID %s (%s): %v\n", pid, name, err)
			code = 1
			continue
		}
		fmt.Printf("killed PID %s (%s) on port %d\n", pid, name, cfg.port)
	}
	return code
}

func main() {
	os.Exit(run(os.Args[1:]))
}