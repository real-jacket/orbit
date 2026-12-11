package main

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestExternalChangeNeedsRescan(t *testing.T) {
	cases := []struct {
		name string
		op   mygo.FileOp
		want bool
	}{
		{"write", mygo.FileWrite, false},
		{"hint", mygo.FileHint, false},
		{"create", mygo.FileCreate, true},
		{"remove", mygo.FileRemove, true},
		{"rename", mygo.FileRename, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := externalChangeNeedsRescan([]mygo.FileEvent{{Op: tc.op}}); got != tc.want {
				t.Fatalf("externalChangeNeedsRescan(%s) = %v, want %v", tc.op, got, tc.want)
			}
		})
	}
	if externalChangeNeedsRescan(nil) {
		t.Fatal("no events must not request a rescan")
	}
}
