package procenv_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Marcel-Goehn/fliesswerk/internal/hook"
	"github.com/Marcel-Goehn/fliesswerk/internal/procenv"
)

// The host env holds the user's own login (ANTHROPIC_API_KEY), gh's token
// in lower case, a Project secret's name and a var an `env` source reads.
var hostEnv = []string{
	"PATH=/bin",
	"HOME=/home/u",
	"gh_token=host-gh",
	"DB_PASS=host-db",
	"SRC_VAR=host-src",
	"ANTHROPIC_API_KEY=host-key",
}

var names = procenv.Names{
	HostOnly:   []string{"GH_TOKEN", "DB_PASS", "API_TOKEN", "SRC_VAR"},
	Harness:    []string{"ANTHROPIC_API_KEY"},
	Credential: map[string]string{"ANTHROPIC_API_KEY": "cfg-key"},
	Login:      []string{"CLAUDE_CONFIG_DIR"},
}

var project = map[string]string{"DB_PASS": "p-db", "API_TOKEN": "p-api"}

var gitEnv = []string{"GIT_TERMINAL_PROMPT=0", "GIT_EDITOR=true", "GIT_PAGER=cat"}

// hostFiltered is the host env without its host-only vars.
var hostFiltered = []string{"PATH=/bin", "HOME=/home/u", "ANTHROPIC_API_KEY=host-key"}

// hostNoHarness is the host env without its host-only and Harness vars.
var hostNoHarness = []string{"PATH=/bin", "HOME=/home/u"}

var allProject = []string{"DB_PASS=p-db", "API_TOKEN=p-api"}

// policy is the Policy of a Run at place, with or without withhold and a
// configured credential.
func policy(place procenv.Place, withhold, credential bool) procenv.Policy {
	in := procenv.Inputs{
		Host:     slices.Clone(hostEnv),
		Project:  project,
		Live:     func() map[string]string { return map[string]string{"AWS_SESSION_TOKEN": "live"} },
		Place:    place,
		Withhold: withhold,
	}
	n := names
	if !credential {
		n.Credential = nil
	}
	return procenv.New(n, in)
}

func TestEnvOfTheFactorysOwnCommands(t *testing.T) {
	type row struct {
		name       string
		place      procenv.Place
		withhold   bool
		credential bool
		env        func(procenv.Policy) []string
		want       [][]string
		absent     []string
	}
	feedback := func(p procenv.Policy) []string { return p.FeedbackCommand() }
	hostHook := func(p procenv.Policy) []string { return p.Hook(hook.Host, []string{"API_TOKEN"}) }
	sandboxHook := func(p procenv.Policy) []string { return p.Hook(hook.Sandbox, []string{"API_TOKEN"}) }
	noLeak := []string{"GH_TOKEN", "SRC_VAR", "AWS_SESSION_TOKEN"}

	var rows []row
	for _, credential := range []bool{false, true} {
		rows = append(rows,
			row{"Feedback command, host, secrets shared", procenv.Host, false, credential, feedback,
				[][]string{hostFiltered, gitEnv, allProject}, noLeak},
			row{"Feedback command, host, secrets withheld", procenv.Host, true, credential, feedback,
				[][]string{hostNoHarness, gitEnv}, append([]string{"ANTHROPIC_API_KEY", "DB_PASS", "API_TOKEN"}, noLeak...)},
			row{"Feedback command, Sandbox, secrets shared", procenv.Sandbox, false, credential, feedback,
				[][]string{gitEnv, allProject}, append([]string{"PATH", "HOME", "ANTHROPIC_API_KEY"}, noLeak...)},
			row{"Feedback command, Sandbox, secrets withheld", procenv.Sandbox, true, credential, feedback,
				[][]string{gitEnv}, append([]string{"PATH", "ANTHROPIC_API_KEY", "DB_PASS", "API_TOKEN"}, noLeak...)},
		)
		for _, withhold := range []bool{false, true} {
			rows = append(rows,
				row{"host Hook declared where = host, on the host", procenv.Host, withhold, credential, hostHook,
					[][]string{hostNoHarness, gitEnv, {"API_TOKEN=p-api"}}, append([]string{"ANTHROPIC_API_KEY", "DB_PASS"}, noLeak...)},
				// https://github.com/Marcel-Goehn/fliesswerk/issues/177: with no
				// Sandbox, a Hook declared where = "sandbox" runs on the host
				// and gets every Project secret, not just the ones it names.
				row{"Hook declared where = sandbox, on the host (#177)", procenv.Host, withhold, credential, sandboxHook,
					[][]string{hostNoHarness, gitEnv, allProject}, append([]string{"ANTHROPIC_API_KEY"}, noLeak...)},
				row{"host Hook declared where = host, with Sandboxes", procenv.Sandbox, withhold, credential, hostHook,
					[][]string{hostNoHarness, gitEnv, {"API_TOKEN=p-api"}}, append([]string{"ANTHROPIC_API_KEY", "DB_PASS"}, noLeak...)},
				row{"Sandbox Hook", procenv.Sandbox, withhold, credential, sandboxHook,
					[][]string{gitEnv, allProject}, append([]string{"PATH", "HOME", "ANTHROPIC_API_KEY"}, noLeak...)},
			)
		}
	}

	for _, r := range rows {
		t.Run(r.name, func(t *testing.T) {
			got := r.env(policy(r.place, r.withhold, r.credential))
			want := slices.Concat(r.want...)
			if !sameSet(got, want) {
				t.Errorf("withhold=%v credential=%v: env = %q, want %q", r.withhold, r.credential, got, want)
			}
			for _, name := range r.absent {
				if has(got, name) {
					t.Errorf("withhold=%v credential=%v: env has %s: %q", r.withhold, r.credential, name, got)
				}
			}
		})
	}
}

func TestEnvOfAStep(t *testing.T) {
	live := []string{"AWS_SESSION_TOKEN=live"}
	cfg := []string{"ANTHROPIC_API_KEY=cfg-key"}
	noLeak := []string{"GH_TOKEN", "SRC_VAR"}
	rows := []struct {
		name                 string
		place                procenv.Place
		withhold, credential bool
		want                 [][]string
		absent               []string
	}{
		{"host, credential, secrets shared", procenv.Host, false, true,
			[][]string{hostNoHarness, gitEnv, allProject, cfg, live}, noLeak},
		{"host, credential, secrets withheld", procenv.Host, true, true,
			[][]string{hostNoHarness, gitEnv, cfg, live}, append([]string{"DB_PASS", "API_TOKEN"}, noLeak...)},
		// https://github.com/Marcel-Goehn/fliesswerk/issues/178: with no
		// configured credential, a host Step keeps the user's own Harness
		// login (ANTHROPIC_API_KEY=host-key), even while the secrets are
		// withheld, unlike a host Feedback command.
		{"host, no credential, secrets shared (#178)", procenv.Host, false, false,
			[][]string{hostFiltered, gitEnv, allProject, live}, noLeak},
		{"host, no credential, secrets withheld (#178)", procenv.Host, true, false,
			[][]string{hostFiltered, gitEnv, live}, append([]string{"DB_PASS", "API_TOKEN"}, noLeak...)},
		{"Sandbox, credential, secrets shared", procenv.Sandbox, false, true,
			[][]string{gitEnv, allProject, cfg, live}, append([]string{"PATH", "HOME"}, noLeak...)},
		{"Sandbox, credential, secrets withheld", procenv.Sandbox, true, true,
			[][]string{gitEnv, cfg, live}, append([]string{"PATH", "HOME", "DB_PASS", "API_TOKEN"}, noLeak...)},
		{"Sandbox, no credential, secrets shared", procenv.Sandbox, false, false,
			[][]string{gitEnv, allProject, live}, append([]string{"PATH", "HOME", "ANTHROPIC_API_KEY"}, noLeak...)},
		{"Sandbox, no credential, secrets withheld", procenv.Sandbox, true, false,
			[][]string{gitEnv, live}, append([]string{"PATH", "HOME", "ANTHROPIC_API_KEY", "DB_PASS", "API_TOKEN"}, noLeak...)},
	}
	for _, r := range rows {
		t.Run(r.name, func(t *testing.T) {
			got := policy(r.place, r.withhold, r.credential).Step()
			if want := slices.Concat(r.want...); !sameSet(got, want) {
				t.Errorf("env = %q, want %q", got, want)
			}
			for _, name := range r.absent {
				if has(got, name) {
					t.Errorf("env has %s: %q", name, got)
				}
			}
		})
	}
}

func TestAStepReadsTheLiveCredentialEnvOnEachCall(t *testing.T) {
	for _, place := range []procenv.Place{procenv.Host, procenv.Sandbox} {
		token := ""
		p := procenv.New(names, procenv.Inputs{
			Host:  hostEnv,
			Place: place,
			Live: func() map[string]string {
				if token == "" {
					return nil
				}
				return map[string]string{"AWS_SESSION_TOKEN": token}
			},
		})
		if got := p.Step(); has(got, "AWS_SESSION_TOKEN") {
			t.Errorf("place %v before the credentials started: env = %q, want no live credential", place, got)
		}
		token = "first"
		if got := p.Step(); !slices.Contains(got, "AWS_SESSION_TOKEN=first") {
			t.Errorf("place %v: env = %q, want the first token", place, got)
		}
		token = "rotated"
		if got := p.Step(); !slices.Contains(got, "AWS_SESSION_TOKEN=rotated") || slices.Contains(got, "AWS_SESSION_TOKEN=first") {
			t.Errorf("place %v: env = %q, want only the rotated token", place, got)
		}
	}
}

func TestInAStepTheLiveCredentialEnvWinsOverTheConfiguredOne(t *testing.T) {
	n := names
	n.Credential = map[string]string{"X": "credential", "Y": "credential"}
	p := procenv.New(n, procenv.Inputs{
		Project: map[string]string{"X": "project"},
		Live:    func() map[string]string { return map[string]string{"Y": "live"} },
		Place:   procenv.Sandbox,
	})
	if got, want := p.Step(), slices.Concat(gitEnv, []string{"X=credential", "Y=live"}); !sameSet(got, want) {
		t.Errorf("env = %q, want %q", got, want)
	}
}

func TestAHostHookGetsNoProjectSecretItDoesntName(t *testing.T) {
	for _, named := range [][]string{nil, {"NOT_A_SECRET"}} {
		got := policy(procenv.Host, false, false).Hook(hook.Host, named)
		if want := slices.Concat(hostNoHarness, gitEnv); !sameSet(got, want) {
			t.Errorf("naming %q: env = %q, want %q", named, got, want)
		}
	}
}

func TestAHostHookNamingASecretTwiceGetsItOnce(t *testing.T) {
	got := policy(procenv.Host, false, false).Hook(hook.Host, []string{"API_TOKEN", "API_TOKEN"})
	if want := slices.Concat(hostNoHarness, gitEnv, []string{"API_TOKEN=p-api"}); !sameSet(got, want) {
		t.Errorf("env = %q, want %q", got, want)
	}
}

func TestPolicyCapturesTheHostEnvOnce(t *testing.T) {
	host := []string{"PATH=/bin"}
	p := procenv.New(names, procenv.Inputs{Host: host, Place: procenv.Host})
	host[0] = "PATH=/changed"
	if got := p.FeedbackCommand(); !slices.Contains(got, "PATH=/bin") {
		t.Errorf("env = %q, want the host env as it was at New", got)
	}
}

func TestCheckStartsTheHarnessWithNoCredential(t *testing.T) {
	// The host env holds the user's own login and a login dir, a configured
	// credential's var, gh's token, a Project secret's name and a home, some
	// in another case.
	host := []string{
		"PATH=/bin",
		"HOME=/home/u",
		"userprofile=C:\\u",
		"CLAUDE_CONFIG_DIR=/home/u/.claude",
		"anthropic_api_key=host-key",
		"AWS_BEARER_TOKEN_BEDROCK=host-bedrock",
		"GH_TOKEN=host-gh",
		"DB_PASS=host-db",
	}
	n := procenv.Names{
		HostOnly:   []string{"GH_TOKEN", "DB_PASS"},
		Harness:    []string{"ANTHROPIC_API_KEY"},
		Credential: map[string]string{"AWS_BEARER_TOKEN_BEDROCK": "cfg-bedrock"},
		Login:      []string{"CLAUDE_CONFIG_DIR"},
	}
	credentials := []string{"ANTHROPIC_API_KEY", "AWS_BEARER_TOKEN_BEDROCK", "GH_TOKEN", "DB_PASS", "AWS_SESSION_TOKEN"}
	for _, r := range []struct {
		name       string
		place      procenv.Place
		credential bool
		want       []string
		absent     []string
	}{
		{"host, configured credential", procenv.Host, true,
			slices.Concat([]string{"PATH=/bin", "HOME=/fresh", "USERPROFILE=/fresh"}, gitEnv),
			append([]string{"CLAUDE_CONFIG_DIR"}, credentials...)},
		{"host, the Harness's own login", procenv.Host, false,
			// With no configured credential its var isn't one: the host env
			// keeps it.
			slices.Concat([]string{"PATH=/bin", "HOME=/fresh", "USERPROFILE=/fresh", "AWS_BEARER_TOKEN_BEDROCK=host-bedrock"}, gitEnv),
			[]string{"CLAUDE_CONFIG_DIR", "ANTHROPIC_API_KEY", "GH_TOKEN", "DB_PASS", "AWS_SESSION_TOKEN"}},
		{"Sandbox, configured credential", procenv.Sandbox, true, gitEnv,
			append([]string{"PATH", "HOME", "USERPROFILE", "CLAUDE_CONFIG_DIR"}, credentials...)},
		{"Sandbox, the Harness's own login", procenv.Sandbox, false, gitEnv,
			append([]string{"PATH", "HOME", "USERPROFILE", "CLAUDE_CONFIG_DIR"}, credentials...)},
	} {
		t.Run(r.name, func(t *testing.T) {
			n := n
			in := procenv.Inputs{
				Host:    host,
				Project: project,
				Live:    func() map[string]string { return map[string]string{"AWS_SESSION_TOKEN": "live"} },
				Place:   r.place,
			}
			if !r.credential {
				n.Credential = nil
			}
			got := procenv.New(n, in).StartCheck("/fresh")
			if !sameSet(got, r.want) {
				t.Errorf("env = %q, want %q", got, r.want)
			}
			for _, name := range r.absent {
				if has(got, name) {
					t.Errorf("env has %s: %q", name, got)
				}
			}
		})
	}
}

func TestCredentialVarsAreEveryVarThatHoldsACredential(t *testing.T) {
	n := procenv.Names{
		HostOnly:   []string{"GH_TOKEN", "DB_PASS"},
		Harness:    []string{"ANTHROPIC_API_KEY"},
		Credential: map[string]string{"AWS_BEARER_TOKEN_BEDROCK": "cfg-bedrock"},
		Login:      []string{"CLAUDE_CONFIG_DIR"},
	}
	for _, r := range []struct {
		name       string
		credential map[string]string
		want       []string
	}{
		{"with a configured credential", n.Credential, []string{"ANTHROPIC_API_KEY", "GH_TOKEN", "DB_PASS", "AWS_BEARER_TOKEN_BEDROCK"}},
		{"with the Harness's own login", nil, []string{"ANTHROPIC_API_KEY", "GH_TOKEN", "DB_PASS"}},
	} {
		t.Run(r.name, func(t *testing.T) {
			n := n
			n.Credential = r.credential
			if got := n.CredentialVars(); !sameSet(got, r.want) {
				t.Errorf("CredentialVars() = %q, want %q", got, r.want)
			}
		})
	}
}

// sameSet reports whether a and b hold the same vars, in any order.
func sameSet(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

// has reports whether env sets name, in any case.
func has(env []string, name string) bool {
	return slices.ContainsFunc(env, func(kv string) bool {
		n, _, _ := strings.Cut(kv, "=")
		return strings.EqualFold(n, name)
	})
}
