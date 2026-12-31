---
title: "Container Runtimes"
description: "Running Easykube on Docker or Podman and the differences between them"
weight: 35
---

Currently, Easykube supports Docker and Podman container runtimes. Each has subtle differences and modes of operation.

Choosing a runtime is done in the Easykube configuration file:

`$ easykube config`

## Docker

Docker is widely used and available on many platforms, often bundled with a desktop manager. In most cases Docker runs with permissive privileges (on default installations it runs as the superuser — root), which has both pros and cons.

On a developer machine, elevated permissions are often acceptable. However, in some organizations Docker is banned due to security concerns.

Easykube has not been tested with rootless Docker. For rootless operation, consider using Podman instead.

However, privileged Docker generally results in less friction.

## Podman

In constrained environments, it is possible to use Easykube together with rootless Podman. If you are migrating from Docker to Podman, there are a few subtle differences you should be aware of.

Image names are not automatically resolved.

Also, you would need to change the ingress NodePorts to unprivileged ports, since you cannot bind to 80 and 443 (unless explicitly configured on your host).