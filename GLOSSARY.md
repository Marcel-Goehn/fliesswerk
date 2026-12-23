# fliesswerk

A software factory that implements a spec's tickets with AFK agents, replacing the implement step of the grill → spec → tickets → implement → review → PR workflow.

## Language

**Factory**:
The tool as a whole: the thing that takes a spec's ready tickets and turns them into commits on a feature branch without a human in the loop.
_Avoid_: Fliesswerk (when the concept is meant; Fliesswerk is the product name), Ralph loop (as a name for the tool), software factory (in prose, fine; in code, use Factory)

**Sandbox**:
The isolated environment in which a Step runs, walling the agent off from everything it doesn't need. It comes in two kinds: a **container Sandbox** (the Step runs in a container) and a **native Sandbox** (the Step runs directly on the user's machine, fenced in by the operating system).
_Avoid_: Host mode (implies no isolation), container (when the concept is meant), VM

**Egress proxy**:
The Factory's built-in forward proxy, and a Sandbox's only way out to the network. It lets a connection through only to hosts on the allowlist (`[sandbox.network] allow` plus the Harness auth method's endpoints), logs every denied host, and chains through the host's corporate proxy.
_Avoid_: Firewall, sidecar (the sidecar is the container that runs the Egress proxy for container Sandboxes)

**Ready for agent**:
The state of a ticket that may be picked up by the Factory, expressed by the `ready-for-agent` label in whichever issue tracker is used.
_Avoid_: Sandcastle label, AFK-ready

**Spec**:
A parent issue describing a feature as a whole; its sub-issues are the Tickets. A Spec is never worked on directly, even if it carries the Ready-for-agent label. A Spec is self-contained: its Tickets depend only on each other and on what is already in the base branch, never on another Spec.
_Avoid_: PRD (in Factory vocabulary), epic

**Ticket**:
An issue that is Ready for agent and is not a Spec: the unit of work an agent implements. When it belongs to a Spec, the Spec's content is part of its context.
_Avoid_: Task, issue (when the workable unit is meant)

**Run**:
One whole execution of the Factory, from the moment it is started until it stops.
_Avoid_: Session, job, loop (as a noun for the execution)

**Claim**:
The mark that a Spec (or a standalone Ticket) is being worked by someone's Runs: the in-progress label, with the claimer as assignee. A Run sets it the first time it takes a Ticket from the Spec. It lasts across Runs until the Spec's last Ticket lands or `fliesswerk release` drops it, and everyone else's Runs skip the Spec meanwhile. A Run works its own claimed Specs first ("finish what's started").
_Avoid_: Lock, lease, reservation

**In review**:
The state of a Spec (or a standalone Ticket) whose work has all landed and waits in an open pull request, expressed by the in-review label. It replaces the Claim when the Factory has finished working on that pull request, Green or Not green (unless the Factory merged it itself, see Auto-merge), ends when the Spec is claimed again for new work, and the Spec closes only when the pull request is merged.
_Avoid_: In PR, done, finished (when the merged state is meant)

**Blocker**:
An issue that must be closed before a Ticket can be worked on, as recorded by the tracker's own blocking relationship. Text in a Ticket's description never makes an issue a Blocker.
_Avoid_: Dependency, prerequisite

**Iteration**:
One pass of a Run's loop: it takes the Tickets that are ready (as many as the Run may work on at once), works each through its Steps, and ends when all of them have finished. Only then does the next Iteration look for ready Tickets again.
_Avoid_: Round, batch, attempt

**Pipeline**:
The fixed, ordered Steps that work goes through, the same for every project. The **Ticket pipeline** takes a Ticket from ready until it lands on the Spec branch. The **Spec pipeline** runs once the Spec's last Ticket has landed and takes the Spec branch to a pull request that is green and In review. A standalone Ticket goes through both, as its own Spec.
_Avoid_: Workflow, flow, process

**Step**:
One part of a Pipeline, with one job, a defined input and a defined way it ends. An **agent Step** runs Sessions with fixed prompts (implement and fix run one, review runs one per Review axis and more to verify the Findings); a **code Step** is done by the Factory itself, without a Session (verify, opening the pull request). A Step may be turned off only if it gates nothing a pull request's trust rests on (intake, which judges a Ticket before it is implemented, is the only one).
_Avoid_: Phase, stage, agent run

**Session**:
One run of the Harness, with one prompt and one report at its end. A Step runs none, one or several.
_Avoid_: Step (for a single Harness run), agent run, invocation

**Step record**:
What the Factory keeps about a Step that ran: the commit it ran on, how it ended, and the Risk reasons and evidence it added. Later Steps and later Runs read it.
_Avoid_: Step result, state, log (the Run log is for people)

**Harness**:
The agent program that runs a Session, e.g. Claude Code, Codex, Pi. Distinct from the model provider it talks to (Anthropic, Bedrock, OpenRouter, …).
_Avoid_: Agent provider, agent CLI, model (when the program is meant)

**Tracker**:
The issue tracker the Factory reads Specs and Tickets from and reports back to (GitHub Issues in v1). Like the Harness, it can be swapped for another one.
_Avoid_: Issue source, backend, provider

**Code host**:
Where the project's repository, its pull requests and their CI checks live (GitHub in v1). Distinct from the Tracker, where the Specs and Tickets live, even when one product is both.
_Avoid_: Host (that is the user's machine), forge, git host, Tracker (for pull requests)

**Feedback command**:
A project command that tells the agent whether its change works (e.g. tests, type check, lint). Declared once per project and made available to every Step.
_Avoid_: Check, script, validation

**Coding standards**:
A project file describing how code should be written. Only the Ticket review checks against it; the implement Step doesn't see it.
_Avoid_: Style guide, conventions (when the file is meant)

**Review**:
A Step in which agents look for defects in code and never change it. The **Ticket review** judges one Ticket's change before it lands. The **Spec review** judges the code on the Spec branch as a whole against the Spec, once the Spec's last Ticket has landed; it does not review the Spec's text.
_Avoid_: Whole-Spec review, branch review, audit

**Review axis**:
One thing a Review looks for, each judged by its own agent session. The Ticket review's axes: **Ticket conformance** (the change does what the Ticket asks, no more and no less: complete, as meant, nothing extra, tested where the Ticket or Spec says), correctness (bugs), security (what someone could do with input nobody expected), and Coding standards, the last only when the project has them. The Spec review's axes: **Spec conformance** (the Tickets together deliver what the Spec asks, no more and no less) and **Integration** (defects that only show where the changes of several Tickets meet).
_Avoid_: Dimension, lens, review type

**Finding**:
A defect a Review reports in a place of the change, on one Review axis, with the reason it is wrong. Only a Finding the Review has confirmed against the code counts; the rest are dropped, except security Findings that can't be confirmed, which become Risk reasons. A confirmed Finding needs fixing, except on Spec conformance, where it becomes a Risk reason, because what the Spec asks and the Tickets didn't deliver is for a person to decide.
_Avoid_: Issue, comment, nit

**Hook**:
A shell command the Factory runs at a named moment of a Run (e.g. when a Sandbox is created), either on the host or inside the Sandbox.
_Avoid_: Callback, lifecycle script

**Project secret**:
A secret value the project's own commands need (e.g. a payment provider's test key), resolved by the Factory on the user's machine. Hooks get it. The agent and the Factory's own Feedback-command runs get it only if the user explicitly chooses so.
_Avoid_: Credential (that is the Harness's own sign-in), env var (when the secret is meant)

**Service**:
A supporting program the Factory starts from the project's compose file (e.g. a database). Each Sandbox gets its own copy with its own data, unless the project marks the Service as shared, in which case one copy serves the whole Run. A Sandbox can reach its Services, while all other network access stays denied.
_Avoid_: Container (when the concept is meant), dependency, backing service

**Protected path**:
A file or directory in the project that the agent may not change, because the Factory itself relies on it (its own configuration, the services it starts). An Iteration that changes one is rejected.
_Avoid_: Read-only file, locked file

**Human review required**:
The state of a pull request that the Factory judges a person must read closely before it is merged, because the change carries a Risk reason. A Green pull request without it is one the Factory **vouches for**.
_Avoid_: Dangerous PR, flagged PR, trust score

**Risk reason**:
The stated cause for Human review required, of a fixed kind (e.g. a database migration, a change to authentication, deleting data), naming the Tickets and files that raised it so the person knows where to look. It is about what the change does, never about how big it is or whether it is finished. The Factory raises one from the changed files, or an agent that judges the work (never the one that wrote it) adds one; an agent can't remove one.
_Avoid_: Flag, warning, risk score

**Risky path**:
A place in the project that its owners say a person must read whenever it changes (e.g. the authentication code), declared with the reason why. A change to one raises a Risk reason.
_Avoid_: Sensitive path, owned path, Protected path (that one may not be changed at all)

**Green**:
The state of a pull request whose checks have all finished without a failure. For a project without CI, it is the state of a pull request whose Feedback commands passed on its latest commit.
_Avoid_: Passing, clean, mergeable (a pull request can be Green and still need a person)

**Not green**:
The state of a pull request that the Factory has stopped trying to get Green: its checks still fail, never finished, or wait for a person. It says the work isn't finished, which is a different thing from Human review required, and such a pull request is never vouched for.
_Avoid_: Red PR, failed PR, broken PR

**Auto-merge**:
The Factory merging a pull request itself, without a person. It happens only when the project has opted in and the Factory vouches for the pull request, and it closes the Spec without it ever being In review.
_Avoid_: Self-merge, auto-approve (nothing is approved in a person's name)
