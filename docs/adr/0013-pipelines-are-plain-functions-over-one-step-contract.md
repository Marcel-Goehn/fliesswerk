# Pipelines are plain functions over one Step contract

[ADR 0012](0012-the-ticket-and-spec-pipelines.md) fixed what the Ticket and Spec pipelines do. This one fixes how they are written, so that a maintainer can add, remove or reorder a Step cheaply while a user still can't configure any of it. Each Pipeline is one ordinary Go function that calls its Steps in order. There is no list or table of Steps and no engine that interprets one. The Pipelines loop (Checks and Review go through Fix on a shared budget, Drive to green loops on its own), so a list would need a routing table, and that is an interpreter with a single program to run. In a function, reordering a Step is moving a few lines, and the order can be read from top to bottom.

Every Step, agent or code, has the same contract: it gets the work (the Ticket or Spec, the branches, the worktree, the Sandbox and the earlier Step records, read-only) and returns one exit: passed, needs fix or hand back, with the Risk reasons and evidence it adds. The Pipeline can't tell an agent Step from a code Step. An agent Step is a Step that starts Sessions through a dependency it was given. A Step never calls another Step, never passes a value to one directly and never writes a Step record. The Pipeline runs every Step through one wrapper that logs it, counts its cost and writes its record, and one shared Fix loop serves the Ticket pipeline, the Spec review and Drive to green, each with its own budget. Because Steps meet only in the records, reordering them changes no signature.

Step records are local JSON files under `.fliesswerk/`, kept per Spec and pinned to the commit the Step ran on. They are what survives a Run: the Risk reasons agents raised, the evidence, and the Fix sessions Drive to green has spent. The Spec pipeline therefore needs no state of its own to resume. It always runs from the top, and a Step whose record is pinned to the current commit reuses it. Records are lost when a later Run happens on another machine or a fresh clone, so the Pipeline fails closed: a landed Ticket without records is a Risk reason, and that pull request is Human review required and shows no evidence for that Ticket. A Spec's records are removed at the start of a Run once the Spec is closed.

That a Step may be turned off is not part of the contract. The config has exactly one such key, `[intake] enabled`, and the Ticket pipeline has one `if` around intake. No other Step can be turned off because no key for it exists, and the config rejects unknown keys.

## Considered Options

- **An ordered list of Steps run by a generic engine:** logging, cost and records come for free, but the Fix loops need routing that the list can't say, so it grows a table of "on needs fix, go to". The wrapper gives the same for free without the engine.
- **A separate interface for agent Steps:** the Pipeline would have to know which Steps use a Harness, and a Step couldn't change kind (as intake does, code first and then an agent) without the Pipeline changing.
- **Typed results passed from Step to Step:** the compiler checks more, but every reorder is a signature change in several places.
- **An "optional" property on every Step, read by generic code:** making review optional would be one flipped flag, which ADR 0012 forbids.
- **Step records in Tracker comments:** they survive a change of machine, but anyone who may comment or edit could forge or clear a Risk reason, and they need a format, parsing and Tracker reads.
- **Step records as git notes on the Spec branch's commits:** pinned and pushed, but one more ref to keep in step, and few people know to look there.

## Consequences

- "Step" in code now means what the glossary says. One run of the Harness is a **Session**: `internal/step` becomes `internal/session`, and the Factory's and the Harness's `Step` types and `RunStep` are renamed to match.
- The switch that turns review off is removed.
- Pull request operations leave the Tracker for a **Code host** interface of their own (find, open, read a head commit's checks, fetch a failed check's log, re-run failed jobs, merge pinned to a commit), each optional one declared as supported or not. Whether a branch is behind its base, and deleting it, are done with git.
