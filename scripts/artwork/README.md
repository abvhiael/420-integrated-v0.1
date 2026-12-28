# 420Integrated Asset Archive Importer (v1)

This is a review-only importer for PNG assets. It does not publish a game, alter application manifests or qualify gameplay. Existing repository qualification and evidence policy remains authoritative.

## Use the importer

1. Prefer a dedicated GitHub Release with the ZIP uploaded as a release asset (not the automatically generated source ZIP). Alternatively commit a ZIP into `artwork-inbox/` on main; the browser upload limit applies, and committing the ZIP retains it in Git history.
2. Open Actions → Import Artwork Archive → Run workflow, selecting main.
3. Select source, enter the exact archive filename (release) and release tag, or the inbox path (repository). Enter the canonical destination directory.
4. Leave dry_run enabled. Optionally set exact dimensions (e.g. 512x512) and require_alpha. Use add mode unless intentionally replacing an existing asset.
5. Review the asset-import-report artifact in the workflow run. It records the ZIP and member SHA-256 digests, dimensions, transparency, action and previous digest. Run again with dry_run disabled to stage the changes in a new review branch and PR. No direct writes to main.
6. Review the PR and run the applicable component-owned integrity, publication, visual and route-isolation gates. Do not merge until required checks and durable evidence archival are satisfied. If GitHub asks to approve workflow runs, approve only the required authorized runs. If PR creation is disabled by repository settings, the branch is retained and a maintainer can open the PR manually.

Example destination: `bong-goggles/web/assets/games/a-buds-life/characters/marigold-marten/`. A ZIP may contain relative subdirectories such as portraits/ or reference/ as specified by the game naming contract. No automatic stripping of enclosing folders.

## Scope and security

The initial allowlist covers existing game directories under `bong-goggles/web/assets/games/`. New application roots must be explicitly reviewed and added to import-policy.json. Lowercase canonical paths only; PNG verification and complete decoding; optional exact dimensions and visible transparency; no symlinks, traversal, duplicate paths, conflicting case, executable files or unsupported compression. The default add mode permits identical files but rejects differing existing files. Replace permits a differing PNG, not deletion. Sync/delete of destination files and non-PNG formats are deliberately unsupported in v1. ZIP limit 512 MiB; individual PNG 50 MiB; total expanded size 1 GiB; 2048 entries; 25 million pixels per image.

Deleting a repository inbox ZIP is optional and occurs only in the review PR. Release assets are not deleted. Git revert is the rollback mechanism after a merge. The import report is a temporary Actions artifact, not a permanent qualification archive; retain qualifying evidence under the existing qualification policy. Canonical per-game manifests and naming/size/alpha contracts still require their own checks. The importer does not change CI scope policies or waive shared/security gates.

The workflow is manually dispatched for imports on main only. Its own regression job also runs on PRs that modify the importer. No unrelated workflow triggers or branch protections are modified.
