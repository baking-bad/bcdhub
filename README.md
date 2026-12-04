# BCD Hub
[![Build Status](https://github.com/baking-bad/bcdhub/workflows/build/badge.svg)](https://github.com/baking-bad/bcdhub/actions?query=branch%3Amaster+workflow%3A%22build%22)
[![made_with golang](https://img.shields.io/badge/made_with-golang-blue.svg)](https://golang.org/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2Fbaking-bad%2Fbcdhub.svg?type=shield)](https://app.fossa.com/projects/git%2Bgithub.com%2Fbaking-bad%2Fbcdhub?ref=badge_shield)

Backend for the [Better Call Dev](https://better-call.dev) contract explorer & developer dashboard.

## Quickstart

### Sandbox

A local Tezos chain ([TezBox](https://github.com/tez-capital/tezbox), Ushuaia protocol, a block every 4 seconds) with the BCD indexer, API and GUI on top. Requires Docker with Compose v2 (`docker compose`).

Download the compose file and the node config it mounts into an empty directory:
```bash
mkdir bcdbox && cd bcdbox
curl -fsSL -o docker-compose.yml https://raw.githubusercontent.com/baking-bad/bcdhub/master/docker-compose.sandbox.yml
curl -fsSL --create-dirs -o build/sandbox/tezbox-node.hjson https://raw.githubusercontent.com/baking-bad/bcdhub/master/build/sandbox/tezbox-node.hjson
```

Pull the images and start the sandbox (`TAG` selects the BCD images, `master` is the latest build):
```bash
export TAG=master    # PowerShell: $env:TAG = "master"
docker compose -p bcdbox pull
docker compose -p bcdbox up -d
```
The first start takes about half a minute: the API and the indexer wait until the node has activated the protocol. Then:
* GUI: http://localhost:8000
* API: http://localhost:15000/v1
* node RPC: http://localhost:20000

Stop the sandbox, or stop it and wipe the chain and the database (they must be wiped together):
```bash
docker compose -p bcdbox down
docker compose -p bcdbox down -v
```

#### From a clone of this repository

```bash
git checkout master && git pull
make sandbox-pull
make sandbox
```
Same URLs as above. Stop with `make sandbox-down`, stop and wipe the chain and the database with `make sandbox-clear`.

* The make targets call the standalone `docker-compose` binary (shipped with Docker Desktop). If you only have the `docker compose` plugin, use the `docker compose -p bcdbox ...` commands from the previous section with `-f docker-compose.sandbox.yml` added.
* On Windows run `make` from Git Bash or WSL, not from PowerShell or cmd.
* If you started the TezBox sandbox before [#1128](https://github.com/baking-bad/bcdhub/pull/1128), run `make sandbox-clear` once after `git pull`: the node volumes changed.

To use a custom node, change `SANDBOX_NODE_URI` of the `api` and `indexer` services in the compose file, and set `SANDBOX_PUBLIC_NODE_URI` (the node URL the GUI uses from the browser, default `http://localhost:20000`) in your shell or `.env` before starting the compose.

## Read more

* [Configuration](./docs/configuration.md)
* [Developer docs](./docs/developer.md)


## Contact us
* Telegram: https://t.me/baking_bad_chat
* Twitter: https://twitter.com/TezosBakingBad
* Slack: https://tezos-dev.slack.com/archives/CV5NX7F2L
* Discord: https://discord.gg/RcPGSdcVSx


## About
This project is the successor of the first [serverless](https://github.com/baking-bad/better-call-dev) version (aka BCD1). It has been rewritten from scratch in Golang.   
Better Call Dev was initially funded and is currently supported by [Tezos Foundation](https://tezos.foundation/).


## License
[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2Fbaking-bad%2Fbcdhub.svg?type=large)](https://app.fossa.com/projects/git%2Bgithub.com%2Fbaking-bad%2Fbcdhub?ref=badge_large)