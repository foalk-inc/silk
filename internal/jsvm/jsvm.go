// Package jsvm runs JavaScript inside udone, with no Node: QuickJS, translated
// to Go (modernc.org/quickjs), so the binary stays one static file with no
// cgo. Prerendering runs the app's server render in it.
//
// A VM has the globals the server renderers of React and Solid use that
// QuickJS lacks (globals.js), and runs timers itself: a render waits for
// none, and time passes only for the timers' sake. QuickJS has no Intl.
package jsvm

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"

	"modernc.org/quickjs"
)

//go:embed globals.js
var globals string

// maxStack bounds the engine's stack. The renderers recurse once per element
// of the page, so the default, 256 KiB, is too little for a large page.
const maxStack = 8 << 20

// VM is one JavaScript engine. It is not safe for concurrent use: run one VM
// per goroutine.
type VM struct {
	vm *quickjs.VM
}

// New starts a VM with udone's globals. console writes to log. Close
// releases it.
func New(log *slog.Logger) (*VM, error) {
	vm, err := quickjs.NewVM()
	if err != nil {
		return nil, fmt.Errorf("start the JavaScript engine: %w", err)
	}
	vm.SetMaxStackSize(maxStack)
	v := &VM{vm: vm}
	if err := vm.RegisterHostFunc("__udoneLog", consoleTo(log)); err != nil {
		return nil, errors.Join(fmt.Errorf("register console: %w", err), vm.Close())
	}
	if err := v.Load("udone:globals.js", globals); err != nil {
		return nil, errors.Join(err, vm.Close())
	}
	return v, nil
}

// consoleTo is the host side of console: the level and the message.
func consoleTo(log *slog.Logger) quickjs.HostFunc {
	return func(args []any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("console: want 2 arguments, got %d", len(args))
		}
		level, _ := args[0].(string)
		msg, _ := args[1].(string)
		switch level {
		case "debug":
			log.Debug(msg)
		case "warn":
			log.Warn(msg)
		case "error":
			log.Error(msg)
		default:
			log.Info(msg)
		}
		return quickjs.Undefined{}, nil
	}
}

// Load runs src, a classic script, not a module: a bundle for the server is
// one script that sets globals. name is for errors.
func (v *VM) Load(name, src string) error {
	if _, err := v.vm.Eval(src, quickjs.EvalGlobal); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if _, err := v.vm.ExecutePendingJobs(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// Call runs the global function name with arg and returns the string it
// returns or its promise resolves to. It runs the promise's jobs and timers
// until the promise settles; a promise that can no longer settle, because
// nothing is left to run, is an error, as is a value that is not a string.
// Canceling ctx interrupts the script.
func (v *VM) Call(ctx context.Context, name, arg string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	stop := context.AfterFunc(ctx, v.vm.Interrupt)
	defer stop()
	fail := func(err error) (string, error) {
		if ctx.Err() != nil {
			return "", fmt.Errorf("%s: %w", name, ctx.Err())
		}
		return "", fmt.Errorf("%s: %w", name, err)
	}
	if _, err := v.vm.Call("__udoneStart", name, arg); err != nil {
		return fail(err)
	}
	for {
		if _, err := v.vm.ExecutePendingJobs(); err != nil {
			return fail(err)
		}
		if err := ctx.Err(); err != nil {
			return fail(err)
		}
		turn, err := v.vm.Call("__udoneTurn")
		if err != nil {
			return fail(err)
		}
		switch turn {
		case "done":
			result, err := v.vm.Call("__udoneResult")
			if err != nil {
				return fail(err)
			}
			return result.(string), nil
		case "idle":
			return fail(errors.New("its promise never settled: nothing was left to run"))
		}
	}
}

// Close releases the VM.
func (v *VM) Close() error {
	return v.vm.Close()
}
