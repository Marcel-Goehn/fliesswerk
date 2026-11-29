# The Ticket and Spec pipelines

Work goes through two fixed Pipelines, the same for every project. The **Ticket pipeline** runs per Ticket on its Ticket branch, inside an Iteration, and ends when the Ticket lands on the Spec branch. The **Spec pipeline** runs once, when the Spec's last Ticket has landed, on the Spec branch, and ends when the pull request is green and In review (or merged, with the opt-in). A standalone Ticket goes through both, as its own Spec. A Step is either an **agent Step** (agent sessions with fixed prompts: one for implement or fix, several for review) or a **code Step** (done by the Factory itself). Whatever can be decided in code is a code Step. Agents only write code, fix failures and judge what code can't.

Today a Ticket runs implement, then review (which also fixes), then verify, and a failed verify reruns implement and review from scratch. The new order runs the deterministic checks before any agent reviews, so review never spends tokens on a change that fails its tests. Failures go to a dedicated Fix Step instead of a full rerun.

## Ticket pipeline

| Step | Kind | Job | Input | Exit |
|---|---|---|---|---|
| Intake *(optional, on by default)* | code pre-checks, then agent (reads the repo, changes nothing) | Judge whether the Ticket can be worked, before implement's Sandbox is created | Ticket, its Spec, Blockers, the repo read-only | passed, or hand back as needs-info; may add Risk reasons |
| Implement | agent | Write the change and its tests, and commit | Ticket, Spec, Feedback commands, Services, recently landed Tickets | passed with commits, or hand back |
| Checks | code | Cheapest first: Protected paths, test-weakening guard, security checks, Feedback commands | Ticket branch diff and worktree | passed, needs fix (failure trimmed in code), or hand back on a hard rule; may add Risk reasons |
| Fix | agent, own prompt | Make the failing checks pass or resolve the verified Findings, changing nothing the Ticket didn't ask for | Ticket, diff, trimmed failure or Findings | passed with commits, back to Checks; hand back after 3 fixes, or earlier when a fix makes no progress |
| Review | read-only agents: one finder per Review axis in parallel, then one verifier; code filters and merges | Find real defects and places where the code misses the Ticket, never fix them | Ticket, Spec, diff, Coding standards, recorded Risk reasons | passed, or needs fix with the verified Findings; may add Risk reasons. After a Fix, a re-check confirms each Finding is resolved |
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

Review only finds; it never changes code. The Factory starts one fresh, read-only finder session per Review axis, in parallel: **Ticket conformance** (complete, as meant, nothing the Ticket didn't ask for, tested at the seams the Ticket or Spec names), **correctness**, **security** and **Coding standards**, the last only when the project has them. Security is its own axis because code can be correct and still insecure, and it needs an attacker's view: untrusted input reaching a dangerous place (injection, path traversal, deserialization), access control, secrets and sensitive data in code, logs or output, crypto misuse, memory and resource safety, unsafe defaults, and races on security checks, each Finding with a concrete attack path. Patterns a tool finds (secret scanners, vulnerable dependencies, static analysers) belong to the security checks in the Checks Step, not to the finder. The Coding standards are the only place for repo-specific review rules, and a standards Finding counts only if it quotes a rule word for word. The built-in list of code smells is gone. One finder per axis is the default. Running more finders on risky changes is for [How the Factory scales rigor per Ticket](https://github.com/Marcel-Goehn/fliesswerk/issues/167).

The Factory puts the Ticket, the Spec, the diff and the changed files into the prompts, and falls back to git commands when the diff is too big. Finders report only Findings that must change before landing, never nits, each with axis, file, lines, claim and why it matters. Finders also see the Risk reasons already recorded and may add new ones (a change a person should look at, such as new attack surface, rather than a defect). Those go straight to Risk reasons, because agents may add them but never clear them. Before verifying, code drops Findings on lines the diff didn't touch and standards Findings whose quote isn't in the file, and merges Findings on overlapping lines. There is no cap on how many. One verifier session then grounds each Finding against the code, ideally by running a throwaway test or a Feedback command, with the Services available. A Finding it can't ground is dropped, except a concrete security Finding, which becomes a Risk reason, because a security bug is often hard to prove without the attack itself. Verified Findings, worst first, go to the Fix Step. After Fix and Checks, a re-check asks only whether each of those Findings is resolved. It raises no new ones, so review doesn't churn. Failed Checks and Findings share one budget of 3 Fix sessions per Ticket. The Ticket is handed back as needs-investigation, listing what is still failing or open, once the budget is spent, or earlier when a round makes no progress (the same check fails with the same output, or the same Finding stays open twice in a row).

Code enforces read-only: a finder that moves HEAD is a Step failure, and anything the verifier leaves behind is discarded. A finder that fails is retried once and then the Ticket is handed back. An axis is never skipped, because a skipped axis would make the change look more checked than it is. All review sessions use the user's one review model setting.

Code merges the Risk reasons it raises itself by kind. Agent-written reasons can't be matched in code, so agents see the recorded ones and only add new ones, and the pull request groups reasons by file.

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
- **One review session that reviews and fixes** (today's `review.md`): self-review is close to chance, and an agent judging its own fix churns. Every product that verifies its findings keeps finding apart from fixing.
- **The built-in list of code smells:** general quality comments with no written rule behind them are the noise every vendor filters out, and because our reviewer edits, they turn into churn and regression risk.
- **Review axes as Harness subagents:** that would tie the Pipeline to one Harness's feature, and the Factory couldn't count each session's cost. A finder may still use subagents inside its own session.
- **Security inside the correctness finder** (as Anthropic's open-source plugin does): correct code can be insecure, and finding that takes a different view. The Claude Code team runs security as its own pass.
- **A finder re-review after every fix, or a cap on the number of Findings:** no vendor publishes an unbounded review-fix loop, and a re-review keeps raising new Findings. A cap would silently drop real defects past it. The Claude Code team and Cursor stop at 3 rounds, Stripe at 2.
- **Code-only intake:** code can't tell whether a Ticket is clear. Requiring a Ticket format would be its only strong lever, and it would hand back good Tickets written in other shapes.
- **An intake agent that reads only the text:** it can't tell whether the Ticket names something real or how its change could be tested.
- **Skipping intake when it fails:** a Step the user left on would silently not run.

## Consequences

- The glossary's Step now covers code Steps. Verify, the checks, Risk reasons and opening the pull request are Steps too, so they can be added, removed and reordered like the agent Steps. How they are composed in code is decided in [How Steps are composed in code](https://github.com/Marcel-Goehn/fliesswerk/issues/171).
- Ticket branches stay as ADR 0002 decided. Each Ticket's worktree commits on a local branch that is never pushed and is deleted when the Ticket lands.
