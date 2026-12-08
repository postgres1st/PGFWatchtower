# Pre-publication review (task 17)

Run on 8 Dec 2026 against `main` at `ad4301561`. This is a checklist of what was checked,
what was found, and what must happen before the repository is made public. The repository
becomes public only after counsel signs off (open questions at the end).

## Result in one table

| Check | Result | Blocks going public? |
|---|---|---|
| Secrets in the tree | Only upstream test fixtures and documentation examples | No |
| Secrets in our own commits since the seed | None found | No |
| Secrets in upstream history | Not rescanned; it is already public in `postgres1st/pfm` | No |
| Percona branding in user-facing UI and package metadata | None found in UI source, README or the RPM config | No |
| Percona branding in `documentation/` | Logos and text remain; the site is not packaged | **Decide**: remove or leave unpublished |
| Licence files | AGPL-3.0 at the root, Apache-2.0 in `admin/`, `agent/`, `utils/`, `build/docker/client/`; no `NOTICE` file | **Counsel** |
| Internal or private references | Two small items, see below | No, but clean up |

## What was run

- A pattern scan (AWS keys, private-key blocks, GitHub/Slack/Google/Stripe tokens, Slack webhooks,
  JWTs, URLs with a password, assigned `password`/`token` strings) over every tracked file, and over
  every line added in our commits since the seed commit `717bd415e`. It is a regex scan, not a
  dedicated secret scanner: it can miss unusual formats. Run GitHub secret scanning (free on public
  repositories) as the second check once the repository is public, or run `gitleaks` locally first.
- Keyword searches for "Percona" by directory, in user-visible strings, external URLs, package
  metadata and image file names.
- A listing of licence files and the author addresses in our commits.

## Secrets

- 66 file-and-pattern hits in the tree, all in upstream test data or examples: test certificates and keys under
  `managed/testdata/pg/certs/` and `agent/utils/tests/testdata/mongodb/`, example connection strings
  with throwaway passwords in tests and documentation, and an AWS example key (`AKIA…EXAMPLE`).
- The `... your private key ...` block in `documentation/docs/install-pmm/install-HA-clustered.md`
  is a placeholder.
- Our own commits since the seed add no matches.
- The old Slack webhook in the history of `go-openapi/spec` (found while mirroring it) is not in this
  repository: PR #27 dropped that fork, so no `spec` history was copied here.

## Percona names and logos

Not found in: UI source (`ui/`), README, the RPM service and nginx config. The remaining mentions are:

| Where | What | Suggested action |
|---|---|---|
| `documentation/` (130 files) | Percona logos (`Percona_Logo_Color.png`, `percona-logomark-one-color-dark.png`, `overrides/.icons/percona/logo.svg`), text, links | Not packaged (see `docs/deferred-documentation-rebrand.md`). Remove the three logo files and the docs-site config before public, or keep the folder out of the public repo. |
| `managed/services/backup/` | Percona XtraBackup messages and doc links; the MySQL backup path | Part of prune v2 (MySQL/MongoDB backup code). Remove with it. |
| `agent/config/config.go` | "Percona Toolkit pt-*-summary" labels | Remove the MySQL and MongoDB entries with prune v2. |
| `build/packages/deb/files`, `build/packer/` | `/usr/local/percona/pmm` paths; `repo.ci.percona.com` at an internal address (`10.30.6.9`) in the AWS and DigitalOcean image builds | Not shipped. Prune `build/packer/`; keep the deb paths until deb packaging is decided. |
| Source comments | Links to `jira.percona.com`, `docs.percona.com`, `percona.com` blog | Harmless provenance. Leave. |
| Copyright headers, `github.com/percona/pmm` module path, `PMM_*` variables | Kept on purpose (identifier policy) | Leave. Licence terms require the notices. |

Trademark use (a name or logo shown to customers as if it were ours or endorsed) is a question
for counsel; the list above is the inventory.

## Licences

- The root `LICENSE` is AGPL-3.0. `admin/`, `agent/`, `utils/` and `build/docker/client/` carry
  Apache-2.0, as upstream does; the others carry AGPL-3.0. Keep every one of these files.
- There is no `NOTICE` file in this tree. Counsel to confirm
  whether the Apache-2.0 parts need one, and what the AGPL source-offer wording in the UI and
  install guides must say (task 15).
- No third-party licence report is generated yet (task 15: SBOM and licence report in `release`).
- No file carries an SPDX identifier; the per-directory `LICENSE` files are the only record.

## Hygiene to fix (not blockers)

- Three of our commits (in PRs #27 and #29) carry the author address `t@t`, a scratch value from a
  local test. It cannot be changed without rewriting published history; leave it, and set
  `user.name`/`user.email` correctly in future sync automation (done in `upstream-sync.sh`).
- Our commit history shows the work address `kamlesh.digarse@postgresfirst.com` on 22 commits.
  Confirm you are happy for it to be public.
- `ui/apps/pmm/src/pages/help-center/HelpCenter.constants.ts` links to `postgresfirst.com/about/contact`.
  Confirm that page exists before publishing.

## Open questions for counsel

1. May the repository be public with Percona copyright headers and the `percona/pmm` module path?
2. Does PostgreSQL-only redistribution, with the product renamed, need any trademark permission or
   notice beyond keeping the licence texts?
3. Is a `NOTICE` file required for the Apache-2.0 directories, and what must the AGPL source offer say?
4. Are the test certificates and keys in `testdata/` acceptable to publish as they are upstream?

## Before flipping to public

- [ ] Counsel answers recorded above.
- [ ] Documentation logos removed, or `documentation/` kept out.
- [ ] Prune v2 remainder (backup, Percona Toolkit labels).
- [x] `build/packer/` removed (pruned via `prune/paths.txt`; the `10.30.6.9` Percona CI host no longer appears in the tree).
- [ ] GitHub secret scanning and push protection enabled on the repository.
- [ ] Branch protection with the required checks (task 14); `CODEOWNERS` added.
- [ ] `PFW_SYNC_TOKEN` secret added if sync PRs should run CI.
