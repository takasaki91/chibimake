package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

type VisitState int

const (
	UnVisited VisitState = iota
	Visiting
	Visited
)

type Target struct {
	Name         string
	Dependencies []string
	Command      string
}

type Resolver struct {
	Rules map[string]Target
	State map[string]VisitState
	Order []string
}

func NewResolver() *Resolver {
	return &Resolver{
		Rules: make(map[string]Target),
		State: make(map[string]VisitState),
		Order: make([]string, 0),
	}
}

func (r *Resolver) AddTarget(name string, deps []string, cmd string) {
	r.Rules[name] = Target{
		Name:         name,
		Dependencies: deps,
		Command:      cmd,
	}
}

func (r *Resolver) Resolve(name string) error {
	currentState := r.State[name]

	if currentState == Visited {
		return nil
	}

	if currentState == Visiting {
		return fmt.Errorf("circular dependency detected: %s", name)
	}

	r.State[name] = Visiting

	if target, exists := r.Rules[name]; exists {
		for _, dep := range target.Dependencies {
			if err := r.Resolve(dep); err != nil {
				return err
			}
		}
	} else {

	}

	r.State[name] = Visited
	r.Order = append(r.Order, name)

	return nil
}

func getModTime(path string) (time.Time, bool) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return time.Time{}, false
	}
	if err != nil {
		return time.Time{}, false
	}
	return info.ModTime(), true
}

func (r *Resolver) needsRebuild(targetName string) (bool, error) {
	targetRule, exists := r.Rules[targetName]
	if !exists {
		return false, nil
	}

	if targetRule.Command == "" {
		return false, nil
	}

	targetTime, targetExists := getModTime(targetName)
	if !targetExists {
		fmt.Printf("[Reason] Target '%s' does not exist.\n", targetName)
		return true, nil
	}

	for _, dep := range targetRule.Dependencies {
		depTime, depExists := getModTime(dep)
		if !depExists {
			return true, fmt.Errorf("dependency '%s' missing for target '%s'", dep, targetName)
		}

		if depTime.After(targetTime) {
			fmt.Printf("[Reason] Dependency '%s' is newer then '%s'.\n", dep, targetName)
			return true, nil
		}
	}
	return false, nil
}

func runCommand(cmdStr string) error {
	fmt.Printf("EXEC: %s\n", cmdStr)

	cmd := exec.Command("sh", "-c", cmdStr)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func (r *Resolver) BuildAll() error {
	for _, targetName := range r.Order {
		shouldBuild, err := r.needsRebuild(targetName)
		if err != nil {
			return err
		}
		if shouldBuild {
			cmd := r.Rules[targetName].Command
			if cmd != "" {
				if err := runCommand(cmd); err != nil {
					return fmt.Errorf("failed to build %s, %v\n", targetName, err)
				}
			}
		} else {
			fmt.Printf("Skip: %s is up to date\n", targetName)
		}
	}
	return nil
}

func ParseMakefile(filename string) (*Resolver, string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, "", err
	}

	defer file.Close()

	r := NewResolver()
	scanner := bufio.NewScanner(file)

	var currentTarget string
	var firstTarget string

	lineNo := 0

	for scanner.Scan() {
		line := scanner.Text()
		lineNo++

		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		if strings.HasPrefix(line, "\t") {
			if currentTarget == "" {
				return nil, "", fmt.Errorf("line %d: command found before target", lineNo)
			}

			cmd := strings.TrimSpace(line)

			t := r.Rules[currentTarget]

			if t.Command != "" {
				t.Command += " && " + cmd
			} else {
				t.Command = cmd
			}
			r.Rules[currentTarget] = t

			continue
		}

		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)

			targetName := strings.TrimSpace(parts[0])
			depStr := strings.TrimSpace(parts[1])

			deps := strings.Fields(depStr)
			r.AddTarget(targetName, deps, "")
			currentTarget = targetName

			if firstTarget == "" {
				firstTarget = targetName
			}
			continue
		}
		return nil, "", fmt.Errorf("line  %d: syntax error", lineNo)
	}
	if err := scanner.Err(); err != nil {
		return nil, "", err
	}
	return r, firstTarget, nil
}

func main() {

	r, defaultGoal, err := ParseMakefile("Makefile")

	if err != nil {
		fmt.Printf("Error: parsing Makefile: %v \n", err)
		return
	}
	targetToBuild := defaultGoal
	if len(os.Args) > 1 {
		targetToBuild = os.Args[1]
	}

	if targetToBuild == "" {
		fmt.Println("No target specified and no default goal found.")
		return
	}

	fmt.Printf("Resolving dependencies for %s ... \n", targetToBuild)

	if err := r.Resolve(targetToBuild); err != nil {
		fmt.Printf("Error resolving: %v\n", err)
		return
	}

	fmt.Println("Build")
	if err := r.BuildAll(); err != nil {
		fmt.Printf("Error building: %v\n", err)
		return
	}
	fmt.Println("----- Done -----")
}
