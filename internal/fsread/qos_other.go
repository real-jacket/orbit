//go:build !darwin

package fsread

func WithBackgroundPriority(fn func()) { fn() }

func WithUtilityPriority(fn func()) { fn() }
