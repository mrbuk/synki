# synki

Small macOS-only Go CLI that synchronizes GitHub access between two laptops:

- **Laptop 1 (Host)** — full network access; the user signs in through Entra ID,
  so login must go through the browser.
- **Laptop 2 (Client)** — restricted; it authenticates with a GitHub
  fine-grained token that was created on the host.

Every mode first ensures the [gh CLI](https://cli.github.com/) is installed at
`~/bin/gh` (downloaded from the latest official release for your CPU
architecture).

## Build

```sh
go build -o synki .
```

## Usage

### Any laptop — install gh only

```sh
synki install
```

Downloads the latest gh CLI release zip and installs the binary to `~/bin/gh`.
If `$HOME/bin` is not in your `$PATH`, the command prints instructions for
adding it. For the current shell:

```sh
export PATH="$HOME/bin:$PATH"
```

To make it permanent, add that line to your shell profile, e.g. for zsh:

```sh
echo 'export PATH="$HOME/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

### Laptop 1 — Host

```sh
synki host
```

1. Runs `gh auth login --web` — the browser flow, which works with Entra ID
   SSO.
2. Opens `https://github.com/settings/personal-access-tokens/new` in the
   browser (GitHub does not offer an API to create personal access tokens):
   pick the resource owner (your org for org repos), select the repositories
   the client needs, and grant at least *Contents: Read and write*. Org-owned
   tokens may need admin approval before they work.
3. You paste the generated token; synki validates it against the GitHub API
   and displays it for transfer to the client laptop.

### Laptop 2 — Client

```sh
synki client add-secret   # paste the token; stored in the macOS Keychain
synki client login        # fetches the token from the Keychain and logs gh in
```

- `add-secret` stores the token in the login Keychain using the `security`
  command (service name `synki-github-token`, account = your macOS user). The
  command is piped through `security -i` so the token never appears in the
  process list.
- `login` reads the token back with
  `security find-generic-password ... -w`, pipes it into
  `gh auth login --with-token`, runs `gh auth setup-git` so plain `git`
  uses gh as credential helper, and prints `gh auth status`.

## Notes

- macOS only — the tool refuses to run on other platforms.
- Tokens are never passed as command-line arguments and prompts disable
  terminal echo.
