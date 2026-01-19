package main

import (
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

	parts := strings.Fields(cmdStr)
	if len(parts) == 0 {
		return nil
	}

	head := parts[0]
	args := parts[1:]

	cmd := exec.Command(head, args...)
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

func main() {
	r := NewResolver()

	r.AddTarget("utils.h", []string{}, "")
	r.AddTarget("main.c", []string{"utils.h"}, "")
	r.AddTarget("main.o", []string{"main.c"}, "touch main.o")
	r.AddTarget("app", []string{"main.o"}, "touch app")

	targetToBuild := "app"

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
