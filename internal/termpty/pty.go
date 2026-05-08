/*---------------------------------------------------------------------------------------------
 *  Copyright (c) Microsoft Corporation. All rights reserved.
 *  Licensed under the MIT License. See LICENSE in the project root for license information.
 *--------------------------------------------------------------------------------------------*/

// Package termpty provides the terminal/PTY primitives for working with process terminals.
// It also supports external terminal emulators attaching to processes via HMP v1-compatible
// terminal host implementations.
// For more information on the HMP v1 protocol, see https://github.com/mitchdenny/hex1b/blob/main/docs/muxer-protocol.md.

package termpty

import (
	"context"
	"time"

	"github.com/microsoft/dcp/internal/hmp1"
	"github.com/microsoft/dcp/pkg/process"
)

// PseudoTerminalProcess represents a running process attached to a pseudo-terminal.
type PseudoTerminalProcess struct {
	// The pseudo-terminal for the process.
	PTY hmp1.PTY

	// Process ID of the running process.
	PID process.Pid_t

	// Identity time of the running process, for disambiguating the process instance in case the OS re-uses the PID.
	// May not be a valid wall-clock time on platforms that do clock shifting (esp. inside containers).
	IdentityTime time.Time

	// UNDONE: make PseudoTerminalProcess a process.WaitableProcess and delete the method below.
	WaitExit func(context.Context) int32
}

// CommandSpec captures everything needed to spawn a process attached to a
// freshly allocated pseudo-terminal. It deliberately mirrors only the inputs
// the underlying ConPTY API needs and is independent of any specific resource
// kind (Executable, Container, ...).
type CommandSpec struct {
	// CommandLine is the full command line in CreateProcessW form (a single
	// string with arguments embedded and quoted as appropriate). Callers can
	// build this via BuildWindowsCommandLine.
	CommandLine string

	// Env is the environment block passed to the child process (each entry
	// is "KEY=VALUE"). May be nil to inherit the parent's environment.
	Env []string

	// WorkingDirectory is the cwd for the child process. Empty inherits the
	// parent's cwd.
	WorkingDirectory string

	// Cols/Rows are the initial dimensions of the allocated PTY. If either
	// is <= 0 the implementation falls back to a sensible default
	// (currently 80x24).
	Cols int
	Rows int
}

// StartProcess allocates a pseudo-terminal and starts a process attached to
// it according to the supplied CommandSpec. The returned Process must be
// closed (via Process.PTY.Close) by the caller when the process exits or the
// terminal is being torn down.
//
// The implementation is platform-specific. See pty_windows.go and
// pty_other.go.
func StartProcess(ctx context.Context, spec CommandSpec) (*PseudoTerminalProcess, error) {
	return startProcessImpl(ctx, spec)
}
