package main

import (
	"reflect"
	"testing"
)

func TestSplitRoots(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		list string
		want []string
	}{
		{name: "single root", list: "README.md", want: []string{"README.md"}},
		{name: "several roots", list: "README.md,docs", want: []string{"README.md", "docs"}},
		{name: "spaces are trimmed", list: " README.md , docs ", want: []string{"README.md", "docs"}},
		{name: "empty entries are dropped", list: "README.md,,docs,", want: []string{"README.md", "docs"}},
		{name: "empty list", list: "", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := splitRoots(tt.list); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("splitRoots(%q) = %#v, want %#v", tt.list, got, tt.want)
			}
		})
	}
}
