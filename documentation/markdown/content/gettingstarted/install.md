---
title: "Install"
description: "Install Easykube and its runtime prerequisites"
weight: 32
---

Welcome! On these pages you will find guides on how to install, operate, and extend Easykube to suit your own use cases.

<a id="install-install"></a>

## Installation

You can install Easykube in a few ways. Here are some of the paths you can choose.

Please note that prebuilt Easykube binaries exist for Windows, Linux, and macOS (the macOS binaries are not signed by Apple). Easykube can run on Windows, but it is recommended to run it in WSL2 or a pure Linux environment. Apple users should build from source.

Starting from scratch, we recommend using the Nix approach. (You can download a binary, but the external binary dependencies must then be managed **yourself**.)

<a id="install-nix"></a>

### Nix

You can use [nix](https://nixos.org/download/#download-nix) to speed up the process. This will build from source and grab the required dependency binaries.

`nix develop github:/torloejborg/easykube`

The command above will fetch and build from source, and automatically make the required binary dependencies available (except Docker). You will then be dropped into a shell with all the tooling available, ready to start using Easykube.

> **Tip: nix (~/.config/nix/nix.conf)**
>
> You may have to add the following to your nix.conf to silence the Nix warnings:
>
> ```text
> extra-experimental-features = nix-command
> extra-experimental-features = flakes
> ```
>
> The Nix flake has three shells. The default `nix develop github:/torloejborg/easykube` will build easykube from source and run tests.
>
> If you cloned the repository, enter the directory and issue `nix develop .#light`. This will drop you into a shell with the supporting tools, but no build or test stage. Useful for development. Build with `go build`.
>
> To contribute documentation, invoke the third shell.
> `nix develop .#docs`. This installs the Hugo toolchain. Edit the Markdown files, render with `make hugo`.

<a id="install-manual"></a>

### Manual Installation

Download the latest easykube binary for your platform [here](https://github.com/torloejborg/easykube/releases).
Extract the archive, rename the binary to `easykube`, `ek`, or whatever you prefer, and make sure it is on your system's PATH.

Use a package manager or download the following software yourself:

* [docker](https://www.docker.com/) / [podman](https://podman.io/)
* [kubectl](https://kubernetes.io/docs/tasks/tools/)
* [kustomize](https://kubectl.docs.kubernetes.io/installation/kustomize/)
* [helm](https://helm.sh/docs/intro/quickstart/#install-helm)
* [k9s](https://k9scli.io/topics/install/) (optional)
* [skopeo](https://github.com/containers/skopeo) (optional, however some addons might require it)

> **Caution:** On some Linux systems, installing the above packages via snap has proved troublesome for Easykube. It may work for you; it may not.

<a id="install-postcheck"></a>

### Post-installation check

Typing `easykube` in your shell should show a warning and usage description.

```text
⚠ expecting /home/jane/.kube/easykube to exist, create the cluster and this message will disappear

bootstrap a single node kubernetes cluster, install development platforms via addon-repositories

hint: start with 'easykube config'
...
```

Also try `easykube status`; this should yield additional warnings.

```text
⚠ expecting /home/jane/.kube/easykube to exist, create the cluster and this message will disappear
Inspecting binary dependencies
✓ kubectl 1.34.1 (~1.34)
✓ docker 28.4.0 (^28)
✓ helm 3.19.0 (~3.19)
✓ kustomize 5.7.1 (~5.7)
...
```

If the checks for the dependency binaries passed, proceed to configuration. If you get a warning about version mismatches for binaries, rectify them, or try your luck.

Next: proceed to ➡️ [configure Easykube](../configure/#configure)