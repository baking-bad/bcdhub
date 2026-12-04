# BCD Hub
[![Build Status](https://github.com/baking-bad/bcdhub/workflows/build/badge.svg)](https://github.com/baking-bad/bcdhub/actions?query=branch%3Amaster+workflow%3A%22build%22)
[![made_with golang](https://img.shields.io/badge/made_with-golang-blue.svg)](https://golang.org/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2Fbaking-bad%2Fbcdhub.svg?type=shield)](https://app.fossa.com/projects/git%2Bgithub.com%2Fbaking-bad%2Fbcdhub?ref=badge_shield)

Backend for the [Better Call Dev](https://better-call.dev) contract explorer & developer dashboard.

## Quickstart

### Sandbox

The simplest way is just to copy the `docker-compose.sandbox.yml` (and `build/sandbox/tezbox-node.hjson` it mounts) to your project. The chain is run by [TezBox](https://github.com/tez-capital/tezbox) with the Ushuaia protocol.

Make sure you have the latest images and run the compose:
```
make sandbox-pull
make sandbox
```
Sandbox UI is now available at http://localhost:8000, node RPC at http://localhost:20000


In order to stop or reset sandbox:
```
make sandbox-down
make sandbox-clear
```

To use custom node URL just change `SANDBOX_NODE_URI` in the docker-compose.sandbox.yml to the appropriate one, and set `SANDBOX_PUBLIC_NODE_URI` (the node URL the GUI uses from the browser, default `http://localhost:20000`) in your shell or `.env` before starting the compose.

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