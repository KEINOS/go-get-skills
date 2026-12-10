# Test Data

These fixtures are read by both package tests and the real-command tests in `make test-e2e`.

- `skills/`: valid front matter, literal and folded multiline descriptions, a directory named archive, and hidden skills beneath .agents.
- `invalid/`: duplicate YAML keys, a missing description, and a mixed tree where a valid skill is encountered before a malformed skill. These errors are intentional.
- `empty/`: a hidden marker preserves an otherwise empty searchable directory.
- `expected/`: reviewed JSON, XML, and Markdown catalogue outputs. The fixture bodies must never appear in these files.

The default catalogue includes archive, docs, and go. Allowing .agents and ignoring archive includes review, docs, and go. The nested hidden skill remains excluded unless explicitly allowed. Explicitly ignoring .agents takes precedence over allowing it.

Expected files are static test oracles. Update them deliberately when the contract changes; tests do not regenerate them. Tests must not modify fixtures in place. Symlink cases remain in temporary-directory unit tests so the saved corpus is portable.
