# The Ticket and Spec pipelines

Work goes through two fixed Pipelines, the same for every project. The **Ticket pipeline** runs per Ticket on its Ticket branch, inside an Iteration, and ends when the Ticket lands on the Spec branch. The **Spec pipeline** runs once, when the Spec's last Ticket has landed, on the Spec branch, and ends when the pull request is green and In review (or merged, with the opt-in). A standalone Ticket goes through both, as its own Spec. A Step is either an **agent Step** (one agent session with one fixed prompt) or a **code Step** (done by the Factory itself). Whatever can be decided in code is a code Step. Agents only write code, fix failures and judge what code can't.

Today a Ticket runs implement, then review (which also fixes), then verify, and a failed verify reruns implement and review from scratch. The new order runs the deterministic checks before any agent reviews, so review never spends tokens on a change that fails its tests. Failures go to a dedicated Fix Step instead of a full rerun.

## Ticket pipeline

| Step | Kind | Job | Input | Exit |
|---|---|---|---|---|
| Intake *(optional, on by default)* | code pre-checks, then agent (reads the repo, changes nothing) | Judge whether the Ticket can be worked, before implement's Sandbox is created | Ticket, its Spec, Blockers, the repo read-only | passed, or hand back as needs-info; may add Risk reasons |
| Implement | agent | Write the change and its tests, and commit | Ticket, Spec, Feedback commands, Services, recently landed Tickets | passed with commits, or hand back |
| Checks | code | Cheapest first: Protected paths, test-weakening guard, security checks, Feedback commands | Ticket branch diff and worktree | passed, needs fix (failure trimmed in code), or hand back on a hard rule; may add Risk reasons |
| Fix | agent, own prompt | Make the failing checks pass, changing nothing the Ticket didn't ask for | Ticket, diff, trimmed failure | passed with commits, back to Checks; hand back after 2 fixes |
| Review | agents find and verify findings, code merges them | Find real defects and places where the code misses the Ticket | Ticket, diff, Coding standards | passed, needs fix, or Risk reasons; if code changed, Checks run again |
| Evidence | code (replays an optional agent-written demo script) | Prove the change works, pinned to the Ticket's final commit | Final commit and the commit the Ticket started from | passed, evidence stored with the Ticket |
| Land | code; merge agent only on conflict | Merge into the Spec branch, verify there, push, close the Ticket | Ticket branch, Spec branch | passed, or hand back |

## Spec pipeline

| Step | Kind | Job | Input | Exit |
|---|---|---|---|---|
| Whole-Spec review *(possible; decided in [Whether a whole-Spec review runs before the PR](https://github.com/Marcel-Goehn/fliesswerk/issues/165))* | agents, code merges findings | Find what only shows when the Tickets meet | Spec, the Spec branch's diff against the base branch | passed, needs fix, or Risk reasons |
| Risk reasons | code | Decide Human review required: rules over the whole diff, together with the Risk reasons Ticket Steps recorded. Agents can add reasons, never remove them | Diff, project facts, recorded Risk reasons | passed, with the list of reasons |
| Open PR | code | Open the pull request, or reuse the open one, with a body built from what every Step recorded | All Step records | passed |
| Drive to green | code watches CI, Fix agent on failures | Get CI green within a cap | Pull request, CI results | green, then In review; or given up, In review with the reason shown |
| Auto-merge | code, opt-in, off by default | Merge when every condition holds | Pull request state, Risk reasons, evidence | merged, or left In review |

Intake first checks in code what is certainly wrong: an empty body, or a Ticket handed back as needs-info that nobody has edited since. Code can't judge the text itself, so an agent then reads the Ticket against the code, like Devin's 🟢/🟡/🔴 scoping. It checks five things: the outcome is stated, acceptance can be checked by something the Feedback commands can run, the Ticket fits one implement session, it doesn't contradict its Spec or the code, and nothing is left that only a human can decide. Precision comes first: it hands back only with a concrete open question, or a concrete split for a Ticket that is too big. There is no 🟡, because no human is waiting to answer, so Devin's 🟡 and 🔴 both become a hand-back. A Ticket handed back for its own sake gets the `needs-info` label. A failing Step, intake included after its one retry, gets `needs-investigation`. Intake passes nothing on to implement except Risk reasons, so it never becomes a plan Step. Implement doesn't judge the Ticket. It keeps `cannot_do` only as a safety net, and its report names whether the cause is the Ticket.

A Step may be turned off only if it gates nothing that Human review required, auto-merge or the evidence rest on. Without such a Step a PR may cost more or turn out worse, but it never looks more trustworthy than it is. Today intake is the only such Step. Users who write their Tickets through grilling can save its cost, and users whose Tickets are weaker get it by default. Whether other Steps become optional is decided on measured cost, not up front.

Every Step reads the Ticket or Spec context, the branch state and what earlier Steps recorded. It ends with exactly one of **passed** (possibly with commits), **needs fix** (with findings or a failure) or **hand back** (the Ticket fails with a reason), and it may add Risk reasons and evidence on top. Only the Factory decides what follows an exit.

No Step may assume a kind of software (web, a browser, a language, a platform). Trust rests on what the project's Feedback commands can run. Recordings of a browser, a terminal or an API are optional extras, never what trust depends on.

Evidence is produced per Ticket, because only there does the Ticket's "before" exist, and the Open PR Step shows it all in the pull request.

Learning from Runs is not part of either Pipeline. Steps record what happened, in code, and a separate code pass outside the Pipelines counts those records across Runs. When something recurs, it proposes a lesson as a small pull request. That pull request is always Human review required, because it changes how the Factory judges work, and it is never auto-merged.

## Considered Options

- **A plan Step** (an agent writes a persisted plan and decision log before implementing, as OpenAI, Anthropic and Kiro do): our Tickets already are that plan, written by a human through grill, spec and tickets. A plan only pays when someone checks it, no human is in the loop to do so, and it costs a whole session per Ticket. A Ticket that is too vague is the intake gate's to catch. An agent may still plan inside its own implement session.
- **Review before the checks** (today's order): it spends review tokens on changes that then fail their tests. Nearly every factory runs its deterministic checks first.
- **A failed check reruns implement and review** (today): it throws away a mostly right change and pays for two sessions to fix one failure. A Fix Step gets only the trimmed failure and the diff.
- **Implement judges the Ticket** (it already can report `cannot_do`): an agent whose job is to implement tends to push on, and it only finds out after a Sandbox and a session have been paid for.
- **Code-only intake:** code can't tell whether a Ticket is clear. Requiring a Ticket format would be its only strong lever, and it would hand back good Tickets written in other shapes.
- **An intake agent that reads only the text:** it can't tell whether the Ticket names something real or how its change could be tested.
- **Skipping intake when it fails:** a Step the user left on would silently not run.

## Consequences

- The glossary's Step now covers code Steps. Verify, the checks, Risk reasons and opening the pull request are Steps too, so they can be added, removed and reordered like the agent Steps. How they are composed in code is decided in [How Steps are composed in code](https://github.com/Marcel-Goehn/fliesswerk/issues/171).
- Ticket branches stay as ADR 0002 decided. Each Ticket's worktree commits on a local branch that is never pushed and is deleted when the Ticket lands.
