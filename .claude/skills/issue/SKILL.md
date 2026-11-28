---
name: issue
description: >-
  Create, comment on or update an issue stored as Markdown in `docs/issues/`,
  in the user's house format (bug, feature or task). Use when the user asks to
  create, open, file or write an issue or ticket ("make an issue for this",
  "open a bug for that"), to comment on one ("note this on issue 3"), or to
  change its status ("close issue 3", "start on 4"). Also use to record
  findings on the issue being worked on during a session. Do not use for pull
  requests.
allowed-tools: Bash, Read, Write, Edit
---

# issue

Issues are files in `docs/issues/`, one per issue. The convention is in
`docs/issues/README.md`; read it first and follow it. Never call `gh`.

## Pick the kind

| Kind | When |
| --- | --- |
| Bug | something does not work the way it should |
| Feature | new behaviour, or a change to how something works |
| Task | docs, CI, dependencies, cleanup, anything else |

Ask only if the kind changes what you write and the request does not say.

## Title

- Plain words, sentence case, no trailing period, no type prefix. Aim for
  <= 60 chars.
- Bug: the symptom. `Picker cancel exits with code 1`
- Feature: the outcome. `Step the picker by category`
- Task: the work, imperative. `Add tests against several task versions`

## Body

Sections per kind, in this order. Drop an optional section rather than fill it
with filler. Keep each one short.

- Bug: What happened, Expected, Steps to reproduce, Environment (optional),
  Logs (optional)
- Feature: Problem, Proposal, Alternatives (optional), Done when (checkboxes)
- Task: What, Why (optional), Done when (checkboxes)

End every issue with an empty `## Comments` section.

Link every code file, ADR, component doc or issue the issue is about with a
relative Markdown link, as in the README's Links section. GitNexus builds its
context graph from those links; a name in backticks alone is not connected.
Only link files that exist; check the path first.

## Writing

Follow the writing style in `CLAUDE.md`. Facts from the conversation only;
never invent versions, errors or steps. If a required section has nothing real
to put in it, ask. One problem or request per issue; propose a split if the
request covers several.

## Create

1. Next id: the highest `NNNN` in `docs/issues/` plus one, or `0001`.
2. Draft the title and body, show them, and wait for an OK.
3. Write `docs/issues/NNNN-<slug>.md` with the frontmatter from the README:
   `id`, `title`, `kind`, `status: open`, `created` (today), optional `labels`.
4. Report the path and the branch to use: `feature/<id>-<desc>`,
   `bugfix/<id>-<desc>` or `chore/<id>-<desc>`.

## Comment

Append under `## Comments` as `### <YYYY-MM-DD>, <author>`, then the text.
Author is `Claude` for your own comments, or the name the user gives. Link
the files a finding is about, as in the body. Never
edit an existing comment. No OK needed for a comment the user asked for; for
comments you add on your own during a session, say in one line that you added
one.

## Status

Edit `status` in the frontmatter (`open`, `active`, `done`, `dropped`). For
`done` and `dropped`, also add a comment: the commit or PR for `done`, the
reason for `dropped`.
