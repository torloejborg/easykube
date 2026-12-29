---
title: "Rationale"
---

<a id="rationale-rationale"></a>

<p class="admonition"><em>
Easykube aims to enable shared development "platforms" via its companion addon repositories.
</em></p>

If Kubernetes are used for workloads, why not re-use the stuff already written? The devops team must have produced something you can reuse. Experiment, develop locally. Break stuff, try again.

Easykube is designed to be a team and individual enabler: Everyone can install and work with a cloud-native application's particular stack locally, all without causing trouble in shared environments.

<a id="rationale-easykube"></a>

**What is it?**

Easykube is built using the [Kind](https://kind.sigs.k8s.io/) project (Kubernetes in Docker) and the [Goja](https://github.com/dop251/goja) JavaScript runtime Go library.

It bootstraps a single-node Kind cluster with opinionated modifications.

It automatically sets up a local [zot](https://zotregistry.dev/v2.1.15/) docker registry for the cluster and connects it.

Based on available addons, a Kind cluster configuration is generated for the particular addon repository's shape. Port forwarding and storage requirements are handled automatically.

Persistent data (if used) survives cluster deletion and recreation. Databases files and downloaded images remain intact.

Addon installation is programmable via the embedded JavaScript library. Highly customizable and extensible; Provision databases, caches, inject secrets, patch deployments - It's local, do things not possible on the real cluster.

Easykube has built-in dependency resolution. Addons can depend on other addons. If you have a large-ish system, with some planning, you can choose to install only the parts you need.

A CoreDNS hack lets you access everything from "localtest.me" — never touch the /etc/hosts (or c:\windows\system32\drivers\etc\hosts) file again. If your addon workloads define many ingresses, you can still make everything work locally.

<a id="rationale-dowith"></a>

## Easykube can help you with

* Enabling your team to install and run your cloud-native application(s) locally.

* Break things; it's OK. Just start over - We learn every day!

* Effortlessly spin up local development stacks: Databases, Web servers, Caches, Workflow engines, OAuth servers, S3-compatible storage - If it runs in kubernetes (or Docker/Podman) - It runs on Easykube.

* Kubernetes can be complicated, use Easykube as a gateway-drug for new team members - Let them experience the challenges of distributed systems firsthand, on their own machines first.

<a id="rationale-donot"></a>

## When not to use Easykube

* Not using kubernetes, and don't care about it.

* If you have a multitude of microservices (say, 20+) - Easykube might not be the thing you are looking for (unless developers are issued powerful machines). Continue putting credits in the cloud providers slot machine.

* Never, ever, spin up easykube in a production setting, or use it for something really important. It's meant for trashing; Try, fail, start over. Run your real workloads on a secured cluster. Easykube is built for local development only.

## When to use Easykube

Starting some pods in a cluster is nice, but easykube is a developer tool, so how can a local cluster help? Everything (almost) Easykube do, could be done with a docker compose-file without all the kubernetes stuff.

True.

However, once you are familiar with installing addons and juggling kubernetes manifests, and your production environment is on Kubernetes anyway, the real power of Easykube is revealed - You gain logical parity.

Containerized applications have the disadvantage that containers (in many ecosystems) must be rebuilt and re-started / redeployed for every change made - when a CI pipeline is involved, this becomes especially troublesome.

Read about a near optimal workflow [here](../../gettingstarted/using/#_a_near_optimal_workflow).
