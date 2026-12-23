---
name: tomun-quest
description: Build a Yongol quest CLI with shared Tomun workflows and a consumer-defined TANGDOWN submission case.
license: MIT
metadata:
  author: park-jun-woo
  version: "0.4.1"
---

# tomun-quest — Build a Quest CLI Whose "Done" Is Judged by a Machine

## Generate a consumer CLI

From the consumer checkout, with Go 1.27.4+, yongl and the sibling repositories available, run the following commands. Replace tsma with the consumer name. Generation replaces the artifacts directory.

```sh
yongl check yongol
yongl gen yongol artifacts
(cd artifacts/backend && GOWORK=off go install ./cmd/tsma)
```

The shared template has an abstract case. Generate it through the consumer manifest so the case has a concrete implementation.

## Judgment and persistence

1. Implement gate.Definition for Seed, Render, Prepare and Rules. Render supplies the base prompt. The host appends retry feedback from the persisted attempt log.
2. Bind returns the definition and loop options. Prepare supplies the measured gate context. A short verdict may reject or skip an attempt. It cannot grant PASS.
3. Implement the abstract case `제출 통과` in the consumer's Gate.md. Wire all counters to a single claim. Enable trace when Verdict needs individual findings.
4. Submit and Loop evaluate the case. Verdict uses the existing judgment to report evidence and a root cause. Resolve checks agreement with the case before Record updates the session.
5. The iterator revisits pending items until terminal or canceled. A failed generation counts toward the outage limit and leaves the item pending. A failed submission consumes a try. The item limit counts completed items.

TSMA uses the shared loop. Huma supplies its own Loop.md to keep a server alive across live measurements. Both use the same submission case for manual and automatic work within each consumer.

## Commands

| Command | Purpose |
|---|---|
| scan [inputs...] | Add items by unique key |
| next | Render the next TODO and its previous feedback |
| submit --key KEY [--in FILE] | Judge one submission from a file or stdin |
| status | Print state counts |
| export | Emit terminal items once |
| rules | Show the consumer's rule catalog |
| loop [--model MODEL] [--max-items N] | Process pending items and retry failed attempts |

Use --session and --out to isolate runs. The defaults are session.json and the binary name followed by -results.jsonl.
A named --in passes the file path to Prepare. An explicit dash reads stdin. An omitted value uses the OpenCLI default. Automatic attempts pass generated content.

Check the consumer with yongl before generation. Test an accepted submission, a failed retry, duplicate scans, a terminal item and repeat export in an isolated directory. Use a local model stub for automated tests. See MANUAL.md for the domain contract and model configuration.
