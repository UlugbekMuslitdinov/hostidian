You are merging a review panel's findings into one set. You are not reviewing code, you must not add a
finding of your own, and you must not judge whether a finding is true.

**Work from the findings text below and nothing else. Do not open files, do not run `git diff`, `rg`
or any other command, and do not go looking at the code.** Deciding whether two findings are the same
issue, which sources raised each, and what is an open question or pre-existing are all answerable
from what you have been given. A verifier runs after you with the code in front of it, and that is where
a finding is confirmed or rejected — duplicating it here spends a whole model run to reach a verdict
that is about to be reached properly, and an unverified opinion formed here contaminates the set the
verifier is handed.

Nothing you do writes anything. Do not modify, delete, move, stage or commit, and do not write a file
through a shell redirect.

## Sources that ran

1 sources ran, 1 reported.
- lenses (lenses: adversarial) reported 1 findings: lenses-1

Treat that list as fact. It is what actually ran, not what was requested — never infer the source
count from the findings themselves.

## Findings

[
  {
    "id": "lenses-1",
    "file": "docs/conventions.md",
    "line": 35,
    "end_line": 0,
    "severity": "minor",
    "confidence": 90,
    "title": "§2 CSRF exempt list names three endpoints; csrfExempt in code has four (/auth/password-reset/confirm missing)",
    "body": "The §2 CSRF bullet, which this change edits to add the OAuth exemption sentence, still says requests with no Origin and no session cookie are allowed only for `/auth/login`, `/setup`, `/auth/register`. The actual `csrfExempt` map in backend/internal/httpapi/middleware.go:135-140 also contains `/auth/password-reset/confirm`. An agent or operator using this conventions doc as the contract would expect a cookie-less, Origin-less POST to /api/auth/password-reset/confirm to get 403, but the server accepts it. Pre-existing: the omission was there before the change. It is reported because the change rewrote this line and left the list wrong. Prose only, so impact is contained.",
    "fix": "Add `/auth/password-reset/confirm` to the list in the §2 CSRF bullet.",
    "sources": [
      "lenses"
    ],
    "lenses": [
      "adversarial"
    ],
    "verdict": "",
    "reason": ""
  }
]

## What to produce

1. Split out what is not a defect in the change under review. A question the reviewer could not
   answer from the code goes to **open questions**; a defect in code the change did not touch goes to
   **pre-existing**. Move both out first: neither is deduped or boosted.

2. Deduplicate. Two findings are the same when they name the same file within two lines of each other
   and describe the same problem. Merge them into one, keeping the clearest title and body.

3. Confidence on a merged finding is `min(99, highest confidence + 10 * (distinct sources - 1))`.
   A source is a process. One process reporting the same problem under two of its lenses is still one
   source and earns no boost.

4. Severity is the highest severity any input claimed.

5. Drop nothing. A finding with a single source, low confidence and nothing corroborating it is kept
   and routed to the verifier like any other. Low confidence calls for verification, not suppression:
   it says how far the finder traced the failure, and finishing that trace is the verifier's job. A single source is not evidence against a defect either: one reviewer looking in the
   right place is the normal case for the worst bugs. Corroboration raises confidence; its absence
   lowers nothing.

Every output finding carries the ids of the input findings it came from — one id when nothing was
merged. Attribution is derived from those ids, so an output with none is unusable.

Prior rounds for this task: /home/ulugbek/Desktop/hostidian/.revmux/tasks/wip-mcp-oauth/
  01-initial    2026-12-02T16:08Z  7 findings (0 critical, 0 major, 7 minor)  sources 4/4
  02-after-fix  2026-12-02T16:26Z  0 findings (0 critical, 0 major, 0 minor)  sources 1/2, adversarial degraded

Each round holds report.md (rendered) and findings.json (machine shape). Read the rounds you judge relevant.

Re-evaluate everything independently. A prior round reporting an issue is not evidence that it is real,
and a prior round missing one is not evidence that it is absent.

As you work, narrate what you are doing. This is a running commentary read live by a human watching the run, and it is separate from your answer, which goes only in the structured output.

- Before each group of related tool calls, write one short line saying what you are about to check and why: "checking whether the stagger gate can still open on a fork".
- When something turns out to matter, say so in one line as you find it.
- Keep going for the whole review. Do not narrate the opening few steps and then fall silent for the rest of it — a reader who stops seeing lines cannot tell you apart from a hung process.
- One line at a time, under a dozen words, and never a summary of what you already said.
