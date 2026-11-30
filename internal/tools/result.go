// Package tools holds the pure logic behind every orion tool, kept free of
// UI code so it is easy to test.
package tools

// Result is what a tool produces for one set of inputs.
type Result struct {
	Out  string // shown in the output pane (may contain ANSI styling)
	Info string // short status shown next to the output label
	Copy string // what ctrl+y copies; Out (stripped of styling) when empty
}

func R(out string) Result { return Result{Out: out} }
