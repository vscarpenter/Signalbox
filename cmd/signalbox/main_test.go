package main

import (
	"slices"
	"testing"
)

// argumentsTests covers the one step main takes before cli.Run, where a
// panic would not be recovered and the Go runtime would exit with status 2.
var argumentsTests = []struct {
	name string
	argv []string
	want []string
}{
	{
		name: "should_return_no_arguments_when_the_vector_is_empty",
		argv: nil,
		want: nil,
	},
	{
		name: "should_return_no_arguments_when_the_vector_holds_only_the_program_name",
		argv: []string{"signalbox"},
		want: nil,
	},
	{
		name: "should_return_everything_after_the_program_name_when_arguments_follow_it",
		argv: []string{"signalbox", "version", "-h"},
		want: []string{"version", "-h"},
	},
}

func TestArguments(t *testing.T) {
	for _, tc := range argumentsTests {
		t.Run(tc.name, func(t *testing.T) {
			got := arguments(tc.argv)
			if !slices.Equal(got, tc.want) {
				t.Errorf("arguments(%q) = %q, want %q", tc.argv, got, tc.want)
			}
		})
	}
}
