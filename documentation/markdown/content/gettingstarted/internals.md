---
title: "Internals"
description: "What happens under the hood when Easykube runs"
weight: 37
---

<a id="internals-internals"></a>

On this page we describe some of the internals, and how Easykube differs from a plain Kind instance.

## Local image registry

The local registry is a [zot](https://zotregistry.dev) instance — the local image cache. You can use the registry as a pull-through registry (if enabled), or push images directly into it (default behavior).

> **Caution:** By default, zot is not configured for sync (it will not check upstream images), but depending on your use case this can be enabled. We recommend enabling this feature if you primarily use private registries; otherwise zot can be aggressive in its communication with upstreams and incur rate limits — this is especially true for Docker Hub without a personal access token.

`easykube stop` will stop the registry and kind-control plane.

`easykube start` will attempt to start the registry and kind-control plane.

Whenever your Easykube cluster is recreated, there is no need to pull images from the internet. The images are cached, and will be pulled from the local registry.

The registry is configured to use HTTPS, because Podman refuses to use insecure registries. To make the SSL errors go away, generate new certificates, or install the `localtest.me.ca.crt` found in `~/.config/easykube` into your trust store.

> **Tip:** To enable zot's image sync feature, edit the `~/.config/easykube/zot-config.json` file, look for the "sync->enable" section, and change it to true — then restart the zot-registry Docker container.

<a id="internals-dns"></a>

## DNS Resolution

It might seem strange that everything is available at *.localtest.me — this is because someone on the internet was kind enough to create a public loopback domain. All DNS requests to localtest.me and any subdomain will resolve to 127.0.0.1.

Easykube takes advantage of this by configuring ingresses to use this hostname. If you are familiar with Apache httpd or another web server, it is fair to say that virtual hosts are generated dynamically whenever a new ingress definition is discovered by Kubernetes.

In the past, we would have had to manually create a virtual host and add an entry in our hosts file.

Sometimes services inside Easykube need to resolve names like something.localtest.me. This won't work because 127.0.0.1 does not point to any [ClusterIP](https://kubernetes.io/docs/concepts/services-networking/service/#type-clusterip).

We can get around this by emulating something called split-DNS: depending on which network you originate from, a different IP address is resolved.

When Easykube is created, the Kubernetes CoreDNS service is patched to intercept addresses from *.localtest.me. Below is an excerpt from the CoreDNS config that accomplishes this:

```text
rewrite stop {
name regex (.*).localtest.me {1}-ext.default.svc.cluster.local
answer auto
}
```

> **Warning:** Currently, ext services can only reside in the default namespace.
> The patch will translate foo.localtest.me into ext-foo.default.svc.cluster.local. So if you create a ClusterIP service with that name, requests originating from within the cluster will resolve to the ClusterIP. External requests will hit the ingress as usual.

> **Tip:** Use **ext services** to emulate services that need to communicate in a transparent way. For example, when testing a CI workflow setup with a Git server (Gitea) and a Jenkins instance, Gitea will define an ext-* ClusterIP service, and Jenkins can then refer to the server with just gitea.localtest.me instead of gitea.default.svc.cluster.local.