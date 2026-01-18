package main

import (
	"fmt"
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
	// Command string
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

func (r *Resolver) AddTarget(name string, deps []string) {
	r.Rules[name] = Target{
		Name:         name,
		Dependencies: deps,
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

func main() {
	r := NewResolver()

	r.AddTarget("utils.h", []string{})
	r.AddTarget("main.c", []string{"utils.h"})
	r.AddTarget("main.o", []string{"main.c"})
	r.AddTarget("app", []string{"main.o"})

	targetToBuild := "app"

	fmt.Printf("Resolving dependencies for %s ... \n", targetToBuild)

	if err := r.Resolve(targetToBuild); err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Build Order:")
	for i, name := range r.Order {
		fmt.Printf("%d, %s\n", i+1, name)
	}
}
