---
title: "Using Easykube"
---

**Prerequisites**

You have [installed](/gettingstarted/install/), [configured](/gettingstarted/configure/), and [booted](/gettingstarted/boot/) easykube

## Basic Usage

To discover available addons, use 🖥 `easykube list` this tells you what can be installed, and what has previously been installed.

🖥 `easykube add <addon>` install that addon including its dependencies

To see what commands easykube orchestrates, you can use the flags
`-v` verbose, or `-d` for dry-run

A typical workflow involves changing some manifests, apply them, and observe the outcome. Do this with

🖥 `easykube add <addon> -fn`

The flag `-f` or `--force`, installs the addon even if previously added. The `-n` or `--no-depends` flag adds only the target addon. If you need to update an image, use the `-p` or `--pull` flag.

The addon system lets you design and experiment with intricate services and their dependencies all wrapped in one fire-and-forget command.

<a id="_a_near_optimal_workflow"></a>

## A near optimal workflow

There are some really neat tricks you can pull off. This involves third party tooling, some are open-source some closed and commercial.

A personal favorite is [Mirrord](https://github.com/metalbear-co/mirrord), it currently sits in the intersection of between opensource and commercial tiers.

With a tool like this, easykube establishes a base-line for all team members, install your application(s) locally - then use tooling to avoid container rebuilds and time-consuming ci pipelines.

The initial runs with a toolchain like this, are truly amazing.