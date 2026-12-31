---
title: "Using Easykube"
description: "What you can do with Easykube once it is installed"
weight: 31
---

**Prerequisites**

You have [installed](../install/), [configured](../configure/), and [booted](../boot/) Easykube.

## Basic Usage

To discover available addons, use 🖥 `easykube list`; this tells you what can be installed and what has previously been installed.

🖥 `easykube add <addon>` installs that addon, including its dependencies.

To see what commands Easykube orchestrates, you can use the `-v` flag for verbose output or `-d` for a dry run.

A typical workflow involves changing some manifests, applying them, and observing the outcome. Do this with:

🖥 `easykube add <addon> -fn`

The `-f` or `--force` flag installs the addon even if it was previously added. The `-n` or `--no-depends` flag adds only the target addon. If you need to update an image, use the `-p` or `--pull` flag.

The addon system lets you design and experiment with intricate services and their dependencies, all wrapped in a single fire-and-forget command.

<a id="_a_near_optimal_workflow"></a>

## A near optimal workflow

There are some really neat tricks you can pull off. This involves third-party tooling — some open-source, some closed and commercial.

A personal favorite is [Mirrord](https://github.com/metalbear-co/mirrord), which currently sits at the intersection of the open-source and commercial tiers.

With a tool like this, Easykube establishes a baseline for all team members: install your application(s) locally, then use tooling to avoid container rebuilds and time-consuming CI pipelines.

The initial runs with a toolchain like this are truly amazing.