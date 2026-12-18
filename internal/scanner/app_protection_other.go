//go:build !darwin

package scanner

import "os"

func appEntrySystemProtected(_ string, _ os.FileInfo) bool { return false }
