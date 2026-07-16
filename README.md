# synki

Small macOS-only Go CLI that synchronizes GitHub access between two laptops:

- **Laptop 1 (Host)** — full network access; the user signs in through Entra ID,
  so login must go through the browser.
- **Laptop 2 (Client)** — restricted; it authenticates with a GitHub classic
  token that was created on the host.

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
Add `~/bin` to your `PATH` if it isn't already.

### Laptop 1 — Host

```sh
synki host                # asks which token type to create
synki host classic        # or pick one up front
synki host fine-grained
```

1. Runs `gh auth login --web` — the browser flow, which works with Entra ID
   SSO.
2. Opens the token creation page in the browser (GitHub does not offer an API
   to create personal access tokens of either kind):
   - **classic** — `https://github.com/settings/tokens/new` pre-filled with
     the scopes the client needs (`repo`, `read:org`, `workflow`). If your
     organization enforces SSO, authorize the new token via **Configure SSO**
     before leaving the page.
   - **fine-grained** — `https://github.com/settings/personal-access-tokens/new`;
     pick the resource owner (your org for org repos), select the
     repositories, and grant at least *Contents: Read and write*. Org-owned
     tokens may need admin approval before they work.
3. You paste the generated token; synki validates it against the GitHub API
   (scope check for classic tokens) and displays it for transfer to the
   client laptop.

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
