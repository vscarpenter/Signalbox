//go:build integration

package gitvectors_test

var inPlaceRows = []string{
	"G1", "G2", "G3", "G4", "G5", "G6", "G7", "G8", "G9", "G10", "G11", "G12", "G13", "G14", "G15", "G16", "G17",
	"G18", "G21",
}

// shadowDirectory is strategy A of section 3.6 of the area spec.
var shadowDirectory = strategy{
	name:   "A",
	rows:   append(inPlaceRows[:len(inPlaceRows):len(inPlaceRows)], "A1", "A2", "A3", "A4", "A5", "A6", "A7", "A8", "A9", "A10"),
	names:  func(*collector, *worktree) {},
	counts: func(*collector, *worktree) {},
}

// privateIndex is strategy D of that section.
var privateIndex = strategy{
	name:  "D",
	rows:  append(inPlaceRows[:len(inPlaceRows):len(inPlaceRows)], "G19", "G20"),
	names: func(*collector, *worktree) {},
}
