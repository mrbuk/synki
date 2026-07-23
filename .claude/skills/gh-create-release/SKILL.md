---
name: gh-create-release
description: Cut a synki release - recommend the next version, bump it in main.go, tag, build the universal macOS binary, and publish it as a GitHub release. Use when the user asks to create/cut/publish a (new) release.
---

# Create a synki GitHub release

Release synki from `main`. The published asset must be a universal macOS
binary named exactly `synki`, because the documented install command
downloads `releases/latest/download/synki`.

## 1. Preconditions

- On `main`, clean working tree, synced with origin (`git pull --ff-only`).
- Go toolchain: `export PATH="$HOME/sdk/go/bin:$PATH"` (not on PATH by default).
- gh lives at `~/bin/gh`. Verify the **active** account is `mrbuk`
  (`~/bin/gh api user --jq .login`); if not, `~/bin/gh auth switch --user mrbuk`.
  Other logged-in accounts have no push rights on mrbuk/synki.
- `gofmt -l . && go vet ./... && go test ./...` must be clean.

## 2. Recommend the version

- Last release: `git describe --tags --abbrev=0` (tags are `v<version>`, e.g. `v0.2`).
- Review `git log <last-tag>..HEAD --oneline`. The project uses a simple
  `0.N` scheme: bump N by one for any user-visible change (features, fixes,
  behavior changes). Docs-only releases usually don't warrant one - say so.
- Recommend the version to the user with a one-line rationale. Proceed with
  it unless they object or asked for a specific version.

## 3. Bump, tag, push

- Set `var version = "<X>"` in `main.go` (plain number, no `v` prefix).
- Commit as `Bump version to <X>` and push to main.
- Tag with the `v` prefix and push: `git tag v<X> && git push origin v<X>`.

## 4. Build the universal binary

```sh
rm -rf dist && mkdir -p dist
GOARCH=arm64 go build -trimpath -ldflags "-s -w -X main.version=<X>" -o dist/synki-arm64 .
GOARCH=amd64 go build -trimpath -ldflags "-s -w -X main.version=<X>" -o dist/synki-amd64 .
lipo -create -output dist/synki dist/synki-arm64 dist/synki-amd64
./dist/synki --version   # must print: synki version <X>
```

## 5. Publish the release

```sh
~/bin/gh release create v<X> dist/synki --title "synki <X>" --notes "<notes>"
```

Notes contain, in this order:
1. `## What's changed` - bullets summarizing the commits since the last tag,
   written for users (not commit messages verbatim).
2. A full-changelog compare link: `https://github.com/mrbuk/synki/compare/<last-tag>...v<X>`.
3. `## Install` - the standard block: universal binary note, `mkdir -p ~/bin`,
   `curl -fsSL -o ~/bin/synki https://github.com/mrbuk/synki/releases/latest/download/synki`,
   `chmod +x`, the quarantine hint (`xattr -dr com.apple.quarantine ~/bin/synki`),
   and the docs link `https://mrbuk.github.io/synki/`.

## 6. Verify

Download `https://github.com/mrbuk/synki/releases/latest/download/synki` to a
scratch location, `chmod +x`, and check `--version` prints the new version.
Delete the scratch download afterwards.
