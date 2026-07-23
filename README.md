# synki

Small macOS-only CLI that synchronizes GitHub access between two laptops:

- **Laptop 1 (Host)** — full network access; it signs in to GitHub with the
  typical browser login.
- **Laptop 2 (Client)** — restricted; it uses token-based access with a
  GitHub fine-grained token that was created on the host.

Every mode first ensures the [gh CLI](https://cli.github.com/) is available
(an existing installation is reused; otherwise the latest release is
installed to `~/bin/gh`).

![synki flow: host creates and encrypts the token, the encrypted block travels over any channel, the client decrypts it into the Keychain and logs gh in](docs/flow.svg)

Full documentation: <https://mrbuk.github.io/synki/>

## Install

### Download the latest version

Download the latest release binary and install it to `~/bin`.

**A — If no proxy is required**, download with `curl`:

```sh
mkdir -p ~/bin
curl -fsSL -o ~/bin/synki https://github.com/mrbuk/synki/releases/latest/download/synki
chmod +x ~/bin/synki
```

**B — If a proxy is required and not available in the terminal**
(e.g. on the client laptop), download `synki` from the
[releases page](https://github.com/mrbuk/synki/releases/latest) with the
browser and move it into place manually:

```sh
mkdir -p ~/bin
mv ~/Downloads/synki ~/bin/synki
chmod +x ~/bin/synki
```

Browser downloads are quarantined by macOS — see the next section.

### If macOS blocks execution

If macOS refuses to run synki ("cannot be opened because it is from an
unidentified developer" or "Apple could not verify..."), remove the
quarantine attribute:

```sh
xattr -dr com.apple.quarantine ~/bin/synki
```

This typically happens when the binary was downloaded with a browser rather
than `curl`.

### Add ~/bin to your PATH

If `$HOME/bin` is not in your `$PATH`, add it for the current shell:

```sh
export PATH="$HOME/bin:$PATH"
```

To make it permanent, add that line to your shell profile, e.g. for zsh:

```sh
echo 'export PATH="$HOME/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

`synki install` prints these instructions too whenever `~/bin` is missing
from your `$PATH`.

### Build from source

```sh
go build -o synki .
install -m 0755 synki ~/bin/synki
```

## Usage

### Any laptop — install gh only

```sh
synki install
```

Installs gh only if it is not already present: an existing gh on `$PATH` or
at `~/bin/gh` is reused. Otherwise the latest gh CLI release zip is
downloaded and the binary installed to `~/bin/gh`.

The download goes through the local synki proxy whenever one is running
(falling back to the environment's proxy settings otherwise) — so on the
client laptop, start the proxy first (see below).

### Laptop 1 — Host

```sh
synki host create-secret
```

1. Runs `gh auth login --web` — the typical browser login.
2. Opens `https://github.com/settings/personal-access-tokens/new` in the
   browser (GitHub does not offer an API to create personal access tokens):
   pick the resource owner (your org for org repos), select the repositories
   the client needs, and grant the *Contents* permission — *Read-only* is
   enough to clone and pull, *Read and write* if the client should push.
   Org-owned tokens may need admin approval before they work.

   ![GitHub fine-grained token form: Repository access selection and the
   Permissions panel with Contents and the required Metadata
   permission](docs/github-token-settings.png)
3. You paste the generated token; synki validates it against the GitHub API.
4. You choose a passphrase, and synki displays the token as a
   passphrase-encrypted block ([age](https://age-encryption.org) ASCII
   armor). Copy the whole block to the client laptop — because it is
   encrypted, any channel is fine, including chat or email.

> **Important:** remember the passphrase. It is not stored anywhere and is
> required on the client laptop to decrypt the token. Transferring the
> encrypted block is up to you — but never send the passphrase along the
> same channel.

### Laptop 2 — Client, step 1: the NTLM proxy

On the restricted client laptop, configure and start the local proxy
**before anything else** — even downloading gh (`synki install`) needs it to
reach GitHub:

```sh
synki proxy configure     # store proxy credentials in the Keychain
synki proxy run           # run the local NTLM proxy on 127.0.0.1:3128
```

`configure` asks for the proxy username (defaults to `$USER`) and password.
The password is stored in the login Keychain (service `synki-proxy`) with an
**empty trusted-application list**, so reading it back always requires your
macOS login password.

`run` fetches the credentials from the Keychain (macOS prompts for your
login password) and starts an
[gontlm-proxy](https://github.com/bdwyertech/gontlm-proxy) NTLM forward
proxy. Flags:

| Flag        | Default            | Meaning                                   |
| ----------- | ------------------ | ----------------------------------------- |
| `--bind`    | `127.0.0.1:3128`   | Listen address (`host:port`)              |
| `--proxy`   | system settings    | Upstream NTLM proxy URL                   |
| `--verbose` | off                | Verbose logging                           |

### Laptop 2 — Client, step 2: store the token & log in

With the proxy running (keep `synki proxy run` open in a separate terminal):

```sh
synki client add-secret   # paste the encrypted block + passphrase
synki client login        # fetches the token from the Keychain and logs gh in
```

- `add-secret` asks for the encrypted block from the host and the passphrase,
  decrypts the token, and stores it in the login Keychain using the
  `security` command (service name `synki-github-token`, account = your macOS
  user). The command is piped through `security -i` so the token never
  appears in the process list.
- `login` reads the token back with
  `security find-generic-password ... -w`, pipes it into
  `gh auth login --with-token`, runs `gh auth setup-git` so plain `git`
  uses gh as credential helper, and prints `gh auth status`.

### gh and the proxy

The gh commands wrapped by the `client` commands (login/setup/status) are
run with `HTTPS_PROXY`/`HTTP_PROXY` pointed at the local proxy
`http://127.0.0.1:3128`; proxy servers already set in the environment are
ignored. `NO_PROXY` is honored, so hosts listed there bypass the proxy.
If nothing is listening on the local proxy address, synki only prints a
warning and uses the environment's proxy settings as-is — nothing fails just
because the proxy is not running, so machines with direct network access
(like the host) work without one. The `host` commands run gh with the
environment as-is — the host laptop has full network access and needs no
proxy redirection.

synki's own downloads and API calls (the gh download in `synki install`,
token validation) also use the local proxy whenever it is running.

To use your environment's own proxy settings instead, pass the
`--use-env-proxy` flag (available on the `client` commands):

```sh
synki client login --use-env-proxy
```

## Notes

- macOS only — the tool refuses to run on other platforms.
- Tokens are never passed as command-line arguments and prompts disable
  terminal echo.
- `synki -v` / `synki --version` prints the version.

## License

[Apache 2.0](LICENSE)
