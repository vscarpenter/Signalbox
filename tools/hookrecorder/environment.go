package main

import (
	"slices"
	"strings"
)

// environment is a list of "NAME=value" entries, as os.Environ returns it.
type environment []string

// lookup returns the value of a variable and whether it is set.
func (e environment) lookup(name string) (value string, set bool) {
	for _, entry := range e {
		if value, found := strings.CutPrefix(entry, name+"="); found {
			return value, true
		}
	}
	return "", false
}

// value returns the value of a variable, or "" when it is not set.
func (e environment) value(name string) string {
	value, _ := e.lookup(name)
	return value
}

// namesWithPrefix returns the sorted names, without the values, of the
// variables whose name starts with prefix.
func (e environment) namesWithPrefix(prefix string) []string {
	names := []string{}
	for _, entry := range e {
		if name, _, found := strings.Cut(entry, "="); found && strings.HasPrefix(name, prefix) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}
