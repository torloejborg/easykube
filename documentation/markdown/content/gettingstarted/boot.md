---
title: "Boot"
description: "Boot a local Kubernetes cluster with easykube boot"
weight: 34
---

<a id="boot"></a>

Prerequisite: ⬅️ [Easykube configured](../configure/#configure)

Now you're ready to boot Easykube.

🖥 `$ easykube boot` is the main command for operating Easykube — try it out. You should see the following output:

```text
✔ ensure container runtime
✔ check free ports
✔ pull kind image: kindest/node:v1.35.0
✔ pull registry image: ghcr.io/project-zot/zot-linux-amd64:v2.1.15
✔ re-configure zot registry
✔ create local container registry
✔ start zot-registry
✔ create easykube-kind cluster
✔ ensure persistence directories
✔ connect registry to kind network
✔ ensure local cluster context
✔ patch coreDNS
✔ ensure addon config map

These addons contribute to cluster configuration

Addon: "temporal.ek.js"
  Ports:
        - 127.0.0.1 7233/TCP -> NodePort 30950

Addon: "immich.ek.js"
  Mounts:
        - /home/jane/.config/easykube/persistence/immich-data -> /sjaneage/immich-data
        - /home/jane/.config/easykube/persistence/immich-extra-volume -> /sjaneage/ext-pictures

Addon: "redis.ek.js"
  Ports:
        - 127.0.0.1 6379/TCP -> NodePort 30971

Addon: "gitea.ek.js"
  Mounts:
        - /home/jane/.config/easykube/persistence/gitea -> /storage/gitea

Addon: "ingress.ek.js"
  Ports:
        - 127.0.0.1 80/TCP -> NodePort 80
        - 127.0.0.1 443/TCP -> NodePort 443

Addon: "postgres.ek.js"
  Ports:
        - 127.0.0.1 5432/TCP -> NodePort 32000

  Mounts:
        - /home/jane/.config/easykube/persistence/postgres-data -> /storage/pg-data
```

Some of the lines beginning with ✔ might be grayed out. This is because we try to keep each step in the boot process idempotent.

The cluster creation report tells us how each addon influenced the Kind configuration. You can inspect the Kind config by viewing the file `~/.config/easykube/easykube-cluster.yaml`

*booting a new Easykube cluster*

![Booting a new Easykube cluster](../../images/boot.svg)

## Reloading configuration changes

There are some limitations on what can be reloaded. For instance, if you create an addon that exposes a new port or defines storage, you will need to destroy and re-create the cluster (because Docker containers are immutable).

However, mirror registries can be configured at will. Simply add a new registry to the main configuration file `~/.config/easykube/config.yaml` and re-issue 🖥 `easykube boot`, and you should see green lines like:

```text
✔ re-configure zot registry
✔ restart zot-registry
✔ ensure local cluster context
```

Easykube manages the zot configuration files whenever the boot command is invoked.

<a id="interact-with-easykube"></a>

## Interacting with Easykube

Whenever we use kubectl to interact with a cluster, kubectl expects a `context` to be available; normally, contexts live in the `~/.kube/config` file. However, Easykube will not interact with that config file — it creates its own `~/.kube/easykube` file.

If you get a warning about not being able to interact with the cluster when running Easykube, then you should set the KUBECONFIG environment variable to include the Easykube file.

*setting the KUBECONFIG environment variable*

```shell
export KUBECONFIG=/homedir/.kube/config:/homedir/.kube/easykube
```

Next steps:

* Discover ➡️ [how to use addons](../addons/)
* Read about ➡️ [the internals of Easykube](../internals/)