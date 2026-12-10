package dev

import (
	"context"
	"sync/atomic"
)

// fakeCompiler compiles with c and counts the files it was given, which
// tells whether the app was walked.
type fakeCompiler struct {
	c        compiler
	compiled atomic.Int32
}

var _ compiler = (*fakeCompiler)(nil)

func (f *fakeCompiler) Compile(ctx context.Context, name string, source []byte) (string, error) {
	f.compiled.Add(1)
	return f.c.Compile(ctx, name, source)
}
