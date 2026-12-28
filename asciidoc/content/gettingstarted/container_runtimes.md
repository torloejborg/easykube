---
title: "Container Runtimes"
---

Currently, easykube supports Docker and Podman container runtimes. Each has subtle differences and modes of operation.

Choosing a runtime is done in the easykube configuration file:

`$ easykube config`

## Docker

Docker is widely used and available on many platforms, often bundled with a desktop manager. In most cases Docker runs with permissive privileges (on default installations it runs as the superuser - root), which has both pros and cons.

On a developer machine, elevated permissions are often acceptable. However, in some organizations Docker is banned due to security concerns.

Easykube has not been tested with rootless Docker. For rootless operation, consider using Podman instead.

However; Privileged Docker generally results in less friction.

## Podman

In constrained environments, it is possible to use easykube together with rootless Podman. If you are migrating from docker to Podman, there are a few subtle differences you should be aware of.

Image names are not automatically resolved.

Also, you would need to change the ingress node ports to unprivileged ports, you cannot bind to 80 and 443 (unless explicitly configured on our host)