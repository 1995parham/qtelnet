# qtelnet

<p align="center">
<img alt="qtelnet: telnet, but over QUIC. A panda types at an old computer, and three glowing lines run from it to a smiling server." src=".github/assets/banner.webp" width="100%">
</p>

[![test](https://img.shields.io/github/actions/workflow/status/1995parham/qtelnet/test.yaml?branch=main&style=flat-square&logo=githubactions&logoColor=white&label=test)](https://github.com/1995parham/qtelnet/actions/workflows/test.yaml)
[![Go version](https://img.shields.io/github/go-mod/go-version/1995parham/qtelnet?style=flat-square&logo=go&logoColor=white&color=00ADD8)](go.mod)
[![QUIC: RFC 9000](https://img.shields.io/badge/QUIC-RFC_9000-E879F9?style=flat-square)](https://www.rfc-editor.org/rfc/rfc9000)
[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-FB7185?style=flat-square)](LICENSE)

`telnet` opens a connection and lets you type into it, which is the quickest way to try a TCP server. qtelnet does the same for [QUIC](https://www.rfc-editor.org/rfc/rfc9000), the protocol under HTTP/3.

- ⌨️ **Type, and it goes.** Every line you write travels on a QUIC stream of its own.
- 👂 **It listens all the time.** What the server sends shows up as it comes, also when you said nothing.
- 🏷️ **Any protocol name.** `--alpn` sets the name that the client and the server must agree on.
- 🧪 **A server to try it with.** A small echo server is in the repository.

## Quick start

**1. Build it.** You need Go.

```bash
git clone https://github.com/1995parham/qtelnet.git
cd qtelnet
go build -o qtelnet ./cmd/client
go build -o qtelnet-server ./cmd/server
```

**2. Start the echo server** in one terminal. It listens on port 8080.

```bash
./qtelnet-server
```

**3. Talk to it** from another one. <kbd>ctrl</kbd>+<kbd>d</kbd> ends the conversation.

```text
$ ./qtelnet 127.0.0.1 8080
 SUCCESS  connected
hello
Echo: hello
salam
Echo: salam
```

## Options

```bash
qtelnet [flags] <address> <port>
```

| Flag | Short | Default | What it does |
| --- | --- | --- | --- |
| `--alpn` | `-a` | `quic-echo` | the protocol name to ask for |
| `--insecure` | `-K` | `true` | does not check the certificate of the server |

> [!WARNING]
> The certificate is **not** checked by default, because a test server rarely has a real one. Add `--insecure=false` when it matters who answers.

## What about HTTP/3?

You can connect to an HTTP/3 server, which is a quick way to see whether it is reachable over QUIC:

```bash
./qtelnet -a h3 cloudflare-quic.com 443
```

You can't write a request by hand, though. HTTP/3 packs its requests in a binary form, so plain text means nothing to it.

## How it works

```mermaid
flowchart LR
    K(["keyboard"]) --> P["prompt"]
    P -->|"a new stream for each line"| S[("QUIC server")]
    S -->|"streams from the server"| A["accepter"]
    A --> T(["screen"])

    classDef me fill:#22D3EE,stroke:#0E7490,color:#042F36
    classDef srv fill:#E879F9,stroke:#86198F,color:#3B0540
    class P,A me
    class S srv
```

Both halves run at the same time, in [`prompt.go`](internal/handler/prompt.go) and [`accept.go`](internal/handler/accept.go). qtelnet reads only the streams that the server opens, so your server must answer on a new stream, as the [echo server](cmd/server/main.go) does.

<details>
<summary><b>Install it with <code>go install</code></b></summary>

That works too, but Go names the program after its folder, so it is called `client`:

```bash
go install github.com/1995parham/qtelnet/cmd/client@latest
```

</details>

## License

[GPL-3.0](LICENSE). The illustration in the banner was made with an image model.
