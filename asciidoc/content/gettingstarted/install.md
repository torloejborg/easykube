---
title: "Install"
---

Welcome! On these pages you will find guides on how to install, operate, and extend Easykube to suit your own use cases.

<a id="install-install"></a>

## Installation

You can install Easykube in a few ways; here are some of the paths you can choose.

Please note that pre-built easykube binaries do exist for Windows, Linux, and macOS (Binaries for macOS are not signed with Apple). Easykube can run on Windows, but it's recommended to run easykube in WSL2 or a pure Linux environment. Apple users should build from source.

Starting clean, we recommended to use the Nix approach. (You can download a binary, but external binary dependencies must be explicitly managed by **yourself**)

<a id="install-nix"></a>

### Nix

You can use [nix](https://nixos.org/download/#download-nix) to speed up the process. This will build from source and grab the required dependent binaries.

`nix develop github:/torloejborg/easykube`

The Above command will fetch and build from sources, automatically make available the required binary dependencies (except Docker). Then, you will be dropped into a shell with all tooling available and can start using easykube.

> **Tip: nix (~/.config/nix/nix.conf)**
>
> You may have to add the following to your nix.conf in order to silence Nix warnings:
>
> ```text
> extra-experimental-features = nix-command
> extra-experimental-features = flakes
> ```
>
> The Nix flake has three shells. The default `nix develop github:/torloejborg/easykube` will build easykube from source and run tests.
>
> If you cloned the repository, enter the directory and issue `nix develop .#light` This will drop you into a shell with supporting tools, no build test stage. Useful for development. Build with `go build`
>
> To contribute documentation, invoke the third shell.
> `nix develop .#docs`. This installs the Hugo toolchain. Edit the Markdown files, render with `make hugo`.

<a id="install-manual"></a>

### Manual Installation

Download the latest easykube binary for your platform [here](https://github.com/torloejborg/easykube/releases).
Extract the archive, rename the binary to `easykube`, `ek`, or whatever you prefer, make sure it is on your system's PATH.

Use a package manager or download the following software yourself:

* [docker](https://www.docker.com/) / [podman](https://podman.io/)
* [kubectl](https://kubernetes.io/docs/tasks/tools/)
* [kustomize](https://kubectl.docs.kubernetes.io/installation/kustomize/)
* [helm](https://helm.sh/docs/intro/quickstart/#install-helm)
* [k9s](https://k9scli.io/topics/install/) (optional)
* [skopeo](https://github.com/containers/skopeo) (optional, however some addons might require it)

> **Caution:** On some Linux systems, installing the above packages via snap has proved troublesome for easykube. It may work for you; it may not.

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

If the checks for the dependent binaries passed. Proceed to configuration. If you get a warning about version mismatches for binaries, rectify, or try your luck.

Next: proceed to ➡️ [configure easykube](/gettingstarted/configure/#configure)