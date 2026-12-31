---
title: "Contributing"
description: "How to contribute to Easykube"
weight: 41
---

This is an open-source project; pull requests are welcome.

Use Nix to get all the tools you need for development.
A Nix flake provides three shell variants:

* default
* light
* docs

## Default

First, make sure you have Nix installed; this is described [here](../../gettingstarted/install/#install-nix).

Then clone the repository. The default shell will set everything up and compile easykube. However, this can get tedious during development, so it is recommended to use the **light** variant instead.

## Light

🖥 `nix develop .#light`

This creates a shell with all the tools needed for building and testing.

## Docs

Another shell is available on the `docs` branch. This branch is dedicated to writing documentation and comes with an additional set of tools.

🖥 `nix develop .#docs`

Currently, no GitHub Actions workflow is set up to generate and publish documentation. This means the workflow is semi-manual, which is useful because you can review the results before publishing.

We use [Hugo](https://gohugo.io/) to generate the static documentation site from Markdown sources.

Generate the documentation with:

🖥 `make hugo` — The output is generated into the `/docs` directory.

Then commit, push, and create a PR.