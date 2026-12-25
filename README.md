# Orchard

**Tend every repo.** Orchard is a desktop app that keeps every git repository on your computer in
one place: add the ones you already have (or scan a folder for all of them), clone new ones, and
update one, a few or all of them with a click instead of visiting each folder.

Built in Go with [Giode](https://github.com/xmhrnx/giode) (GPU-rendered, no webview) and packaged
with the Giode CLI for Windows, macOS and Linux.

Website: [xmhrnx.github.io/orchard](https://xmhrnx.github.io/orchard/)

![Repositories](docs/screenshots/repositories.png)

## Keeping Orchard up to date

Orchard checks GitHub at launch and every six hours. Direct installations
ask before downloading the matching package, verify it and ask again before
installing it for the next launch.
Store copies check for releases and leave installation to the store.
Turn off **Automatic updates** in **Settings → Orchard updates** to disable
background checks. Manual checks remain available in Settings and the
command palette.

- macOS checks the app bundle, signature and signing team before replacing the
  installed copy. Run Orchard from a writable Applications folder.
- Windows Setup asks for administrator approval. Microsoft Store installations
  receive updates through the Store.
- Linux uses polkit and the system DEB or RPM package manager. A standalone
  `orchard` executable in your home folder on Debian-based systems updates in place.

## What it does

**Your whole orchard at a glance**
- Every tracked repository with its branch, incoming and outgoing commits, local changes, stashes
  and problems (no upstream, errors), with a one-line summary of the whole list.
- Sections by host (github.com, gitlab.com, your own server, local remotes, no remote) by
  default, or by your own groups, or none. Fold a section away or update everything in it.
- Filter by state (changed, behind, ahead, issues), search by name, path, branch or group, and
  organise repositories into groups and pins.
- **Update all**, **Fetch all**, or check a few and update, fetch, push, group or untrack them
  together. Updates run in parallel with a configurable limit, stash local changes around the
  pull if you want, and report a summary.
- Everything stays current on its own: commits, branch switches, tags, stashes and remotes changed
  anywhere (a terminal, an editor, another app) show within seconds, and so do edited files in the
  repository on screen. Orchard watches git's own files for this and never touches the network.
- Optional background fetch (off by default) keeps the incoming counts fresh; it only fetches, and
  skips repositories that need a login Orchard doesn't have.
- For HTTPS repositories on the host of a connected account (self-hosted GitLab included), git
  signs in with that account's token, sent only to that host, so private repositories don't
  prompt for passwords.
- Add a folder, drop folders on the window, or scan a directory tree and pick which of the found
  repositories to add.
- Remove repositories from the list, or delete them with their files: the folders go to the
  Trash or Recycle Bin, after Orchard names any work that exists only on this computer.

**Any host that speaks git**
- Clone by URL from GitHub, GitLab, Gitea/Forgejo/Codeberg, Bitbucket, Azure DevOps or any
  self-hosted server, with live progress.
- Connect accounts (GitHub, GitLab, Gitea/Forgejo, Bitbucket; public or self-hosted) to browse
  your repositories and **clone many at once**. Manual access tokens stay in the system
  credential store (Keychain, Credential Manager, Secret Service).
- Orchard automatically connects accounts signed in through `gh auth login` and
  `glab auth login` at launch and when you open **Accounts**. It uses the CLI for API
  and HTTPS Git credentials. Existing connections keep their priority. Disconnecting
  skips that login on future scans and leaves the CLI signed in.
  Use **Accounts → Connect account** to reconnect, select a different GitHub login,
  or enter an access token manually.

**Run and build your projects**
- Orchard recognises Giode apps, npm projects (also pnpm, yarn and bun) and Go modules, and puts
  their commands in the repository header.
- Giode: **Run** (`giode run`, which becomes Stop while the app runs) and **Build** with a target
  dropdown checked against `giode doctor`: targets this computer can't build say why. Tick the
  targets once; Orchard remembers them per repository, so Build is one click after that. A target
  missing its tools has a **Set up** link that runs `giode doctor install` in the console (the
  Android SDK and a JDK, NSIS, Gio's Linux libraries, Xcode's command-line tools); when system
  packages need an administrator, the password is asked for in a dialog. A Giode menu runs doctor,
  sets up every target at once, upgrades Giode in the project, updates the giode CLI, bumps the
  version, and opens or cleans the build output.
- Install and unlock Coffer to create or reuse an Android release
  keystore, build a signed iOS IPA, or sign and notarize a macOS app or DMG.
  **Create keystore.release** also prepares `ANDROID_KEYSTORE_BASE64` and
  `GIODE_KEYSTORE_PASS` in the matched app’s Coffer Secrets for Giode CI.
  See [local release signing with Coffer](docs/coffer-signing.md).
- npm: **Run**, **Dev** and **Build** for the `start`, `dev` and `build` scripts that exist,
  installing dependencies first when `node_modules` is missing.
- Output streams into a console under the page, with Stop and Run again. Tasks keep running
  while you look at other repositories, and stop when Orchard quits.

**Inside a repository**
- **History**: a commit tree with curved, coloured lanes across all branches that reloads itself
  after a pull, fetch or commit (made in Orchard or anywhere else), stays at the top, and marks the
  commits that just arrived; search; a detail panel with the message, patch and actions (branch
  or tag here, check out, cherry-pick, revert, reset).
- **Changes**: staged and unstaged files with diffs that follow your edits as you save,
  stage/unstage/discard (double-click to stage), commit, amend, commit & push.
- **Branches**: local and remote, switch, merge, rebase, rename, prune merged branches, and
  **delete several at once** (on the server too for remote branches).
- **Tags**: create, push, and **delete any number of tags at once**, locally or everywhere, in a
  single push. Orchard suggests a name from recent version changes, preserving prefixes,
  zero padding and prerelease patterns such as `v1.50.0-alpha.1` → `v1.51.0-alpha.1`.
- **Releases**: GitHub, GitLab and Gitea/Forgejo releases with their notes rendered and their
  downloads and how many times each was downloaded; create releases (from an existing or new
  tag, as drafts or pre-releases, with generated notes on GitHub), publish drafts, and **delete
  many releases at once**, optionally removing their tags from origin and this computer too.
  The release form offers up to two tag suggestions when the history supports both.
- To retry a failed build, choose **Recreate tag and release** from a tag’s menu or
  the circular arrow on a release row. You can also choose **Recreate** in release details.
  Orchard checks the current branch on origin, even if you haven't pulled. With a detached
  checkout it checks origin's default branch. A newer local commit can include an unpushed fix.
  The confirmation shows the old and new commits. If there is no newer commit or the branches
  have diverged, Orchard leaves the tag and release alone. It verifies the tag on origin
  before publishing the release.
  It keeps the version, title, notes, draft or prerelease settings and tag annotation.
  If a previous attempt failed after deleting the release, retry from Tags to reuse the
  saved release details. If there is no release or saved copy, Orchard publishes a new
  release using the tag name and any tag annotation as notes. This requires a connected
  account with release access. A local-only tag will be published to origin.
  Moving a signed tag requires a new signature using your Git signing configuration.
  **Attached files, asset links and download counts are lost.** If publishing fails,
  Orchard reports the path to a private recovery file containing the release details.
  Creating a release or draft brings the new entry into view automatically.
- **Stashes** and **Remotes**: everything you'd expect.
- **Pull requests**: list open pull/merge requests and **close or merge many at once**.
- **Workflows**: CI runs from GitHub Actions, GitLab pipelines and Bitbucket Pipelines with live
  status (the list refreshes itself while runs are going), filters for active, failed and
  succeeded runs, **re-run, cancel or delete many runs at once**, and start a workflow by hand on
  any branch or tag.
- **Insights** shows stars, forks, watchers, open issues and pull requests, release downloads
  by release and filename, repository views, unique visitors and clones over the last 14 days,
  referring sites and popular pages. It also shows commits by week and weekday, languages, top
  contributors and the community standards checklist. GitHub provides all these metrics and
  restricts traffic data to people with push access. GitLab reports stars, forks, issues,
  merge requests, commits, languages, contributors and a month of fetches. Gitea, Forgejo and
  Bitbucket report repository statistics, languages and download counts where available.
- **GitHub Pages** appears in Insights for repositories with Pages enabled. Open the site and
  check its publishing source, custom domain, HTTPS setting, latest deployment and any reported
  errors. Details depend on Pages and Deployments read access. GitHub provides visitor counts
  for the repository only. Website traffic requires separate analytics.
- Pull requests, releases, CI runs and insights reload on their own while their tab is open (and
  after a push or a new tag).
- **Rewrite**: what git doesn't make easy. Remove files or folders from all of history, scrub
  leaked secrets, fix an author identity, strip large files, find the largest files ever
  committed, squash recent commits, reword or undo the last commit, and force-push the result.
  Uses `git-filter-repo` when installed and falls back to `filter-branch`.

**Quality of life**
- Command palette (`Ctrl/⌘+K`) to jump to any repository or run any action.
- Shortcuts: `Ctrl/⌘+Shift+U` update all, `Ctrl/⌘+Shift+F` fetch all, `F5` refresh,
  `Ctrl/⌘+1/2/3/,` for the pages, `Alt+←` back.
- Open a repository in the file manager or a terminal, copy paths and hashes.
- The top bar shows the orchard as a row of trees, one per repository: green tips are clean,
  orange ones are changed files, amber ones commits to push, and pink roots commits to pull.
  Click a tree to open its repository. The filters over the list use the same colours.
- Dark ("night orchard") and light ("morning orchard") themes in bark, leaf and bone, the
  system's own window frame styled to match (on a Mac the content runs under the title bar, with
  the native traffic lights), and animated transitions.

![Running and building](docs/screenshots/project.png)

![History](docs/screenshots/history.png)

![Bulk tag deletion](docs/screenshots/tags.png)

![Workflows](docs/screenshots/workflows.png)

![Releases](docs/screenshots/releases.png)

![Insights](docs/screenshots/insights.png)

## Requirements

- [Git](https://git-scm.com) on the `PATH`. Use Git 2.31 or later for Orchard to pass connected account tokens through per-command environment settings.
- Optional: [git-filter-repo](https://github.com/newren/git-filter-repo) for the fastest history
  rewrites and for scrubbing secrets and stripping large files.

## Building

```bash
go install github.com/xmhrnx/giode/v2/cli/cmd/giode@v2.0.23-alpha.1
```

```bash
giode run
```

```bash
giode build linux windows
```

Packages land in `dist/<platform>`. macOS builds need a Mac with Xcode (`giode build macos dmg`).
`giode doctor` lists what this computer is missing. Use the Giode CLI to compile the `.gox` views. It generates Go code only for the build, so there are no generated files to commit.

On Linux, Gio needs the usual development headers:

```bash
sudo apt install gcc pkg-config libwayland-dev libx11-dev libx11-xcb-dev libxkbcommon-x11-dev libgles2-mesa-dev libegl1-mesa-dev libffi-dev libxcursor-dev libvulkan-dev
```

```bash
giode fmt -check .
giode test -vet=all ./...
giode test -race -tags=integration -vet=all ./...
```

## Layout

```
main.go              wiring only: window config, workspace, root view
giode.toml           app metadata for the Giode CLI
site/                the one-page website at orchard.giode.dev
assets/              app icon (brand/icon.svg is the source), UI glyphs, fonts
internal/
  gitx/              the git engine: runs the git CLI (status, log, sync, branches, tags,
                     stashes, remotes, diffs, clone with progress, history rewriting)
  graph/             lays out commit history as lanes for the tree
  forge/             GitHub, GitLab, Gitea/Forgejo and Bitbucket APIs (pull requests, CI runs, releases)
  store/             settings, repositories and accounts on disk
  batch/             bounded parallel work over many items
  core/              the workspace: tracked repositories, bulk operations, accounts
  project/           recognises Giode, npm and Go projects; giode doctor and build targets
  tasks/             runs project commands and keeps a bounded console history
  coffer/            verifies the local Coffer app and retrieves project signing inputs
  signing/           stages, signs and verifies release artifacts
  tools/             finds git, giode, go and npm, also outside a desktop app's PATH
  trash/             moves folders to the system trash
ui/                  GOX views and their Go state and event handlers
  app.gox            the root view and page transitions
  theme/             palettes, fonts and shared style tokens
  env/               what screens share: window, workspace, toasts, navigation
  shell/             window bar, top bar, command palette and Coffer connection
  components/        controls, trees, rows and dialogs shared across features
  screens/
    overview/        repository list, scanning and removal
    account/         connected hosting accounts
    clone/           clone form and remote browser
    settings/        application preferences
    repository/      header and tab navigation for the open repository
      project/       run, build, signing controls and task console
      history/       commit graph and details
      changes/       file selection, diffs, staging and commits
      branch/        branch list and actions
      tag/           local and remote tags
      release/       release list, creation and assets
      stash/         saved work
      remote/        Git remotes
      pull/          pull requests
      workflow/      CI runs and workflow dispatch
      insights/      charts and Pages status
      rewrite/       history rewrite tools
```

Keep each UI component in one `.gox` file. Place feature-specific rows, cards and dialogs
beside their screen. Put reusable controls in `ui/components`. Use named GOX attributes
for options and callbacks, and `<visible>` for conditional children. Bind stateful
controls once. Keep event handlers, data loading, iteration, layout adapters and tests
in ordinary Go files beside the views that use them. The `internal` packages
have no UI dependency. Background work posts results back to the UI thread.

The integration suite uses temporary Git repositories and renders the repository tabs
in memory. It needs no hosting account or display server.

## Fonts

Inter, JetBrains Mono and Bricolage Grotesque are bundled under the SIL Open Font License; their licenses are in
`assets/fonts`.
