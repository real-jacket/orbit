package main

import (
	"testing"

	"github.com/mymoles/mole-studio/internal/analyze"
)

func TestClassifyRestrictedWithGrant(t *testing.T) {
	const systemReason = "macOS 系统保护的目录，授予完全磁盘访问权限后也无法读取；未计入本次扫描"
	for _, test := range []struct {
		name    string
		granted bool
		input   analyze.RestrictionInfo
		want    analyze.RestrictionInfo
	}{
		{"directory access without grant", false,
			analyze.RestrictionInfo{Path: "~/Library/Services/Example.workflow", Reason: analyze.ReasonNotOwner, Kind: "system"},
			analyze.RestrictionInfo{Path: "~/Library/Services/Example.workflow", Reason: analyze.ReasonNotOwner, Kind: "access"}},
		{"directory access with grant", true,
			analyze.RestrictionInfo{Path: "~/Library/Services/Example.workflow", Reason: analyze.ReasonNotOwner},
			analyze.RestrictionInfo{Path: "~/Library/Services/Example.workflow", Reason: analyze.ReasonNotOwner, Kind: "access"}},
		{"denied without grant", false,
			analyze.RestrictionInfo{Path: "~/Library/Containers/Example", Reason: analyze.ReasonDenied},
			analyze.RestrictionInfo{Path: "~/Library/Containers/Example", Reason: analyze.ReasonDenied, Kind: "permission"}},
		{"denied with grant", true,
			analyze.RestrictionInfo{Path: "~/Library/Containers/Example", Reason: analyze.ReasonDenied},
			analyze.RestrictionInfo{Path: "~/Library/Containers/Example", Reason: systemReason, Kind: "system"}},
		{"other reason without grant", false,
			analyze.RestrictionInfo{Path: "~/Example", Reason: "measurement limit", Kind: "limit"},
			analyze.RestrictionInfo{Path: "~/Example", Reason: "measurement limit", Kind: "limit"}},
		{"other reason with grant", true,
			analyze.RestrictionInfo{Path: "~/Example", Reason: "read error"},
			analyze.RestrictionInfo{Path: "~/Example", Reason: "read error"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			list := []analyze.RestrictionInfo{test.input}
			classifyRestrictedWithGrant(list, test.granted)
			if list[0] != test.want {
				t.Fatalf("restriction = %+v, want %+v", list[0], test.want)
			}
		})
	}
	classifyRestrictedWithGrant(nil, true)
	classifyRestrictedWithGrant([]analyze.RestrictionInfo{}, false)
}
