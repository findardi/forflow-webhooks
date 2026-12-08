---
name: handoff
description: Compact the current conversation into handoff/handoff.md so a fresh session (after /clear) can pick up the work.
argument-hint: "What will the next session be used for?"
disable-model-invocation: true
---

Write a handoff document summarising the current conversation so a fresh agent can continue the work after `/clear`.

Save it to `handoff/handoff.md` at the project root (`$CLAUDE_PROJECT_DIR`). Create the `handoff/` directory if missing. Overwrite the file every time; never append. The directory is git-ignored; never commit it.

Before writing, gather facts with `git branch --show-current`, `git log --oneline -5` and `git status --short`. Do not guess state you can check.

Use these sections, in this order. Keep each one short. Write "None" when a section has nothing.

1. **Meta**: date and time written, branch, HEAD commit (short hash + subject), uncommitted files. Tell the next agent every claim was true at that time but may have moved on: re-check branches, commits and files before acting.
2. **Last feature**: what was finished. Reference commits, migrations, endpoints and routes by hash or path.
3. **WIP**: work left half done, where it stopped, and the exact file or step to resume from.
4. **Design decisions**: choices made in this session and why. Include options rejected and the reason.
5. **Problems found**: issues hit or noticed but not solved. Record them only; do not propose fixes (learning project: the user designs the fix).
6. **Next stage**: what the user plans next, and what they asked to discuss first.
7. **Verification**: commands used to check the work (for example `make migrate-up`, `make generate`, `go build ./...`, `bun run check`) and their last result.
8. **Suggested skills**: skills the next agent should call with the Skill tool, and when.

Do not duplicate content already captured elsewhere (CLAUDE.md, specs, ERD images, commits, diffs). Reference them by path or hash instead.

Redact sensitive information: API keys, secrets, passwords, tokens, `.env` values, personal data.

If the user passed arguments, treat them as the focus of the next session and tailor the document to it.

End by printing the file path and a one-line summary.
