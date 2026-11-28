// Package procenv decides the env of every process the Factory starts: who
// gets the Harness's credential, which Project secrets reach which process,
// and what of the host's own env is passed on. It takes plain, resolved
// inputs and answers, per kind of process, the complete base env for the
// place it runs in.
package procenv

import (
	"maps"
	"slices"
	"strings"

	"github.com/Marcel-Goehn/fliesswerk/internal/git"
	"github.com/Marcel-Goehn/fliesswerk/internal/hook"
)

// Names are what the env policy works from that is known as soon as the
// secrets are resolved: its static name lists and the configured
// credential.
type Names struct {
	// HostOnly are variables of the Factory's own env no process it starts
	// inherits: gh's token variables, the Project secrets' names and every
	// variable an `env` source reads.
	HostOnly []string
	// Harness are the Harness's credential variables.
	Harness []string
	// Credential is the configured credential's env, nil when the Harness
	// signs in with its own login.
	Credential map[string]string
	// Login are the variables that point the Harness at a login of its own.
	Login []string
}

// CredentialVars are the variables that hold a credential in a Step or
// Hook: the Harness's credential variables, the host-only ones and the
// configured credential's own.
func (n Names) CredentialVars() []string {
	return slices.AppendSeq(slices.Concat(n.Harness, n.HostOnly), maps.Keys(n.Credential))
}

// Place is where a process runs.
type Place int

const (
	// Host is the Factory's own machine: a process inherits the host env,
	// filtered.
	Host Place = iota
	// Sandbox is a Sandbox, where nothing of the host's env goes in.
	Sandbox
)

// Inputs are the resolved values a Policy is built from.
type Inputs struct {
	// Host is the host's env, as os.Environ gives it. New captures it.
	Host []string
	// Project are the Project secrets, by env name.
	Project map[string]string
	// Live returns the credential env that changes during a Run: the
	// Bedrock keeper's env and the credential-file var. It returns nothing
	// until the credentials have started. Nil is the same as returning
	// nothing.
	Live func() map[string]string
	// Place is where the Run's Sandboxes put its processes.
	Place Place
	// Withhold keeps the Project secrets from the agent and the Feedback
	// commands.
	Withhold bool
}

// Policy answers the env of each kind of process of one Run (or `check`).
type Policy struct {
	names Names
	in    Inputs
}

// New is the Policy for names and in. It captures the host env, so a later
// change to the caller's slice doesn't reach it.
func New(names Names, in Inputs) Policy {
	in.Host = slices.Clone(in.Host)
	return Policy{names: names, in: in}
}

// Step is the env of a Step, before the Harness's own invocation env: git's
// env, the configured credential, the Project secrets unless they are
// withheld, and the live credential env, read anew on each call because the
// keeper's credentials rotate during a Run. On the host it starts from the
// host env without host-only variables, and without the Harness's
// credential variables when a credential is configured, so the configured
// one wins over the user's own. With none configured, the user's own login
// stays, even while the secrets are withheld (see
// https://github.com/Marcel-Goehn/fliesswerk/issues/178).
func (p Policy) Step() []string {
	var env []string
	if p.in.Place == Host {
		unset := p.names.HostOnly
		if p.names.Credential != nil {
			unset = slices.Concat(unset, p.names.Harness)
		}
		env = p.hostWithout(unset)
	}
	env = append(env, git.NonInteractiveEnv...)
	added := map[string]string{}
	if !p.in.Withhold {
		maps.Copy(added, p.in.Project)
	}
	maps.Copy(added, p.names.Credential)
	if p.in.Live != nil {
		maps.Copy(added, p.in.Live())
	}
	return appendVars(env, added)
}

// FeedbackCommand is the env of the Feedback commands the Factory runs
// itself. They run the agent's code, so they get no more than the agent's
// own commands: on the host the host env without host-only variables, and
// the Project secrets unless they are withheld. While they are, the host
// env loses any Harness credential too. In a Sandbox only git's env and the
// unwithheld Project secrets go in.
func (p Policy) FeedbackCommand() []string {
	var env []string
	if p.in.Place == Host {
		unset := p.names.HostOnly
		if p.in.Withhold {
			unset = slices.Concat(unset, p.names.Harness)
		}
		env = p.hostWithout(unset)
	}
	env = append(env, git.NonInteractiveEnv...)
	if !p.in.Withhold {
		env = appendVars(env, p.in.Project)
	}
	return env
}

// Hook is the env of a Hook declared at where (hook.Host or hook.Sandbox)
// that names the Project secrets names. A Hook gets no credential of the
// Factory's own. A Hook in a Sandbox gets git's env and every Project
// secret. A Hook on the host gets the host env without host-only and
// Harness variables, and only the Project secrets it names, unless it is
// declared where = "sandbox" (see
// https://github.com/Marcel-Goehn/fliesswerk/issues/177): then it gets all
// of them.
func (p Policy) Hook(where string, names []string) []string {
	if where == hook.Sandbox && p.in.Place == Sandbox {
		return appendVars(slices.Clone(git.NonInteractiveEnv), p.in.Project)
	}
	env := p.hostWithout(slices.Concat(p.names.HostOnly, p.names.Harness))
	env = append(env, git.NonInteractiveEnv...)
	if where == hook.Sandbox {
		return appendVars(env, p.in.Project)
	}
	named := map[string]string{}
	for _, n := range names {
		if v, ok := p.in.Project[n]; ok {
			named[n] = v
		}
	}
	return appendVars(env, named)
}

// StartCheck is the env `check` starts the Harness with to see that it
// starts, with no credential (see ADR-0007). On the host it is the host env
// without any variable that holds a credential or points the Harness at a
// login of its own, with home as HOME and USERPROFILE, and git's env. In a
// Sandbox it is git's env only.
func (p Policy) StartCheck(home string) []string {
	var env []string
	if p.in.Place == Host {
		env = p.hostWithout(slices.Concat(p.names.CredentialVars(), p.names.Login, []string{"HOME", "USERPROFILE"}))
		env = append(env, "HOME="+home, "USERPROFILE="+home)
	}
	return append(env, git.NonInteractiveEnv...)
}

// hostWithout is the host env without the variables unset names, in any
// case.
func (p Policy) hostWithout(unset []string) []string {
	return slices.DeleteFunc(slices.Clone(p.in.Host), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return slices.ContainsFunc(unset, func(u string) bool { return strings.EqualFold(u, name) })
	})
}

// appendVars appends vars to env as NAME=value, in name order.
func appendVars(env []string, vars map[string]string) []string {
	for _, k := range slices.Sorted(maps.Keys(vars)) {
		env = append(env, k+"="+vars[k])
	}
	return env
}
