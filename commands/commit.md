---
name: commit
description: Commit workflow covering identity, signing, notices, and AI transparency
---

# Commit workflow

Local addition (2026-12-08): Adapted from
<https://github.com/PierreFritsch/bookstore/blob/main/.claude/commands/commit.md>
for any coding agent. Use this workflow whenever committing in this repository.

Before committing, set the repository-local identity and signing policy:

```sh
git config --local user.email "PierreFritsch@users.noreply.github.com"
git config --local user.signingkey 83EC4B38DC62477F221A6DB4874B362F5DBE7083
git config --local commit.gpgsign true
```

Review the changes, follow AGENTS.md, run relevant checks, and stage only the
intended files. Use a concise commit message describing the final change.

Before staging, check modified files for license and notice obligations:

- Update the root NOTICE file with a summary of changes to this repo's local
  modifications. Do not use NOTICE to add or change license terms; preserve
  existing upstream attribution entries.
- In each modified upstream file, add or update a prominent dated modification
  notice using its native comment syntax. Identify the material changes in that
  file. A NOTICE entry or Git commit alone does not satisfy Apache License 2.0
  section 4(b) when distributing modified files.
- For new files, mark them as local additions and use appropriate license
  headers. Do not copy an upstream author's copyright claim onto newly authored
  code.
- Include LICENSE and NOTICE in release archives; retain applicable third-party
  licenses. Keep the GoReleaser archive configuration consistent with this.

Append AI transparency trailers as defined in the [AI Transparency section of
AGENTS.md](../AGENTS.md). Use the model ID you are actually running on — do not
hardcode a version. Example:

```
AI-assisted: true
AI-assistant: claude-code/claude-sonnet-4-6
AI-role: generation
```

Omit the trailers entirely if no AI was involved in the change.

For new commits, both author and committer email must be
<PierreFritsch@users.noreply.github.com>. Check for environment variables or
command options that override the configured identity. Do not silently change
another contributor's attribution when committing their work; report any
conflict with this repository's email policy.

After committing, inspect the stored author and committer metadata:

```sh
git show -s --format='Author: %an <%ae>%nCommitter: %cn <%ce>' HEAD
```

Confirm the raw commit has a gpgsig header signed by key
83EC4B38DC62477F221A6DB4874B362F5DBE7083 (<PierreFritsch@users.noreply.github.com>).

If the owner's latest unpublished commit used the wrong email, repair it
only when rewriting history is authorized:

```sh
git commit --amend --no-edit --reset-author
```

This resets the author identity and author timestamp. It fixes only the
latest commit; earlier commits require a separate authorized history rewrite.
Recheck both email fields afterward. Never rewrite upstream history or push
rewritten history without user authorization.

Changing Git configuration does not change existing commits. GitHub's email
privacy setting does not remove addresses already stored in commit objects.
