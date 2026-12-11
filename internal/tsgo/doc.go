// Package tsgo holds udone's copy of TypeScript's compiler, from
// typescript-go, which keeps its packages under internal/ where another
// module cannot import them. udone check (internal/check) runs it. The copy
// is generated: change it only by running sync, at the version in VERSION.
package tsgo

//go:generate go run ./sync
