package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type command struct {
	section string
	desc    string
	line    string
}

func parse(path string) ([]command, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var cmds []command
	var section, desc, pending string
	inBlock := false
	var cont strings.Builder

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if !inBlock {
			switch {
			case strings.HasPrefix(line, "```bash"):
				inBlock = true
			case strings.HasPrefix(line, "---"):
				section = pending
			case strings.TrimSpace(line) != "":
				pending = strings.TrimSpace(line)
			}
			continue
		}
		switch {
		case strings.HasPrefix(line, "```"):
			inBlock = false
		case strings.HasPrefix(line, "#"):
			desc = strings.TrimSpace(strings.TrimLeft(line, "#"))
		case strings.TrimSpace(line) == "":
		default:
			if strings.HasSuffix(line, "\\") {
				cont.WriteString(strings.TrimSuffix(line, "\\") + " ")
				continue
			}
			cont.WriteString(line)
			full := cont.String()
			cont.Reset()
			d := desc
			if d == "" {
				d = full
			}
			cmds = append(cmds, command{section: section, desc: d, line: full})
		}
	}
	return cmds, scanner.Err()
}

func run(c command, retries int) bool {
	for attempt := 0; attempt <= retries; attempt++ {
		fmt.Printf("RUN: %s\n  $ %s\n", c.desc, c.line)
		cmd := exec.Command("bash", "-c", c.line)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err == nil {
			fmt.Printf("PASS: %s\n", c.desc)
			return true
		}
		if attempt < retries {
			fmt.Printf("RETRY (%d/%d): %s\n", attempt+1, retries, c.desc)
		}
	}
	fmt.Printf("FAIL: %s\n", c.desc)
	return false
}

func main() {
	retries := flag.Int("retries", 2, "retries per command")
	flag.Parse()

	files := flag.Args()
	if len(files) == 0 {
		var err error
		files, err = filepath.Glob("TESTING*.md")
		if err != nil || len(files) == 0 {
			fmt.Fprintln(os.Stderr, "no TESTING*.md files found")
			os.Exit(1)
		}
	}

	failed := false
	for _, f := range files {
		fmt.Printf("=== %s ===\n", f)
		cmds, err := parse(f)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, c := range cmds {
			if run(c, *retries) {
				continue
			}
			failed = true
			if strings.HasPrefix(c.section, "Start up") {
				fmt.Println("Start up failed, aborting")
				break
			}
		}
	}
	if failed {
		os.Exit(1)
	}
}
