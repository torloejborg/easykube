---
title: "Addons"
description: "How addons work, where they live, and how to add your own"
weight: 36
---

<a id="addons-addons"></a>

<a id="addons-repositories"></a>

## Addon repositories

In essence, an addon is simply a collection of Kubernetes YAML files, Kustomize files, or Helm charts, orchestrated by JavaScript, with built-in dependency management and convenient tooling.

Addons are organized in directory structures, typically Git repositories shared within an organization or team. Below is an excerpt from the companion addon repository.

```text
├── __jslib <1>
│ ├── 1-easykube.js
│ ├── 2-postgres.js
│ ├── 3-utils.js
│ └── readme.md
├── middleware
│ ├── ingress
│ │ ├── ingress.ek.js <2>
│ │ ├── kustomization.yaml
│ │ └── manifests
│ │ ├── default-cert.yaml
│ │ ├── ingress-controller.yaml
│ │ └── namespace.yaml
```

1. The jslib is a core component of a repository. Here, the Easykube API is defined as a JavaScript class that wraps function calls and delegates to the _ek object exposed by the Go program. You can write common functionality and place it in this folder.

2. The addon script determines how the manifests will be applied. In this example we can see that regular Kubernetes YAML files live in subdirectories. Other addons invoke Helm, Kustomize, or other tooling before applying the rendered YAML with kubectl.

When Easykube is invoked, it recursively scans the addon repository and discovers all addons.

<a id="addons-dissecting"></a>

## Dissecting an Addon

Let's examine an addon in detail. We'll look at the Temporal addon, as it uses some non-trivial features. Below is its listing:

*Temporal addon*

```javascript
let configuration = { //<1>
    description: "An open-source workflow engine", //<2>
    dependsOn : [ "postgres", "ingress" ],
    extraPorts : [ //<3>
    {
        hostPort : 7233,
        nodePort : 30950,
        protocol : "TCP"
    }]
}

let deployment = "temporal-server"
let namespace = "default"

postgres.create("temporal") //<4>

const images = new Map([ //<5>
["temporalio/auto-setup:1.22.1.0", "registry.localtest.me:5001/temporalio/auto-setup:1.22.1.0"],
["temporalio/ui:2.19.0", "registry.localtest.me:5001/temporalio/ui:2.19.0"]
])

easykube
.preload(images) //<6>
.kustomize() //<7>
.waitForDeployment(deployment, namespace) //<8>

easykube.runCommand(deployment, namespace, "tctl", ["--ns", "namespace-a", "n", "re"]) //<9>
.onSuccess((r)=>{console.info(r)})
.onFail((e)=>{console.warn(e)})

easykube.runCommand(deployment, namespace, "tctl", ["--ns", "namespace-b", "n", "re"])
.onSuccess((r)=>{console.info(r)})
.onFail((e)=>{console.warn(e)})
```

A lot is happening here, so let's break it down:

1. Every addon has a configuration directive. The configuration structure is extracted by the main Easykube program and used to construct the Kind cluster configuration.

2. <a id="addons-dependencies"></a>Addons allow you to express dependencies to other addons. In this case, the Temporal addon requires a database and an ingress controller for its UI. Internally, during addon scanning, a dependency graph is created and a topological sort determines the installation order — similar to a build system like Maven, Gradle, Ant, or Make. Tasks depend on other tasks.

3. The extraPorts section contributes to the cluster configuration. Your deployments should define a NodePort service using the same values, but only if the deployment needs to be accessible from your host machine (localhost). In this case, Temporal becomes available on 127.0.0.1:7233.

4. Easykube's public addon repository includes a Postgres database server. This instructs Postgres to create a database named temporal (if it doesn't already exist). Utility functions related to Postgres live in the file 2-postgres.js.

5. A map of images defines a source and destination. 👁 [preload](../js_reference/easykube/#preload)

6. Images are fetched from the internet, re-tagged, and pushed to the local Docker registry. Easykube will not pull images if they already exist in the registry, saving time (at the expense of disk usage). Local deployments refer to images stored in the registry. 👁 [preload](../js_reference/easykube/#preload)

7. Invoking kustomize renders the manifests to a file named .out.yaml and applies them using kubectl. 👁 [kustomize](../js_reference/easykube/#kustomize)

8. waitForDeployment halts execution until the specified deployment becomes ready (with a 30-second timeout). This is useful in local scenarios where we may need to wait for a database to finish initializing. Real workloads should use better readiness strategies. 👁 [waitForDeployment](../js_reference/easykube/#waitForDeployment)

9. Running arbitrary commands inside a container is a useful feature. In this example, the Temporal deployment requires namespace-a and namespace-b to exist. This mechanism can be used to load test data into a database, create a token inside a container, store it as a Kubernetes secret, and much more. 👁 [runCommand](../js_reference/easykube/#runCommand)

<a id="addons-limitations"></a>

## Limitations

It may appear that the jslib has some sort of global context — this is not the case. Every addon is executed in its own isolated context. The jslib files are simply concatenated and evaluated inside each addon's context.

This means you cannot share or maintain global state between addons during script execution.

<a id="addons-author"></a>

## Authoring a new addon

To write your own addon, copy/paste is a reasonable strategy — alternatively, you can use the built-in skaffold generator:

🖥 `$ easykube skaffold --name myaddon --location utils`

This generates a simple addon skeleton you can adapt for your own purposes. The location parameter is relative to the root of the addon repository.

<a id="work-with-images"></a>

## Working with Docker images in Easykube

Almost every addon requires some kind of OCI image to be useful.

Currently, there are three ways to deploy images:

### Plain deployments

Apply Kubernetes YAML and don't bother with image names and repositories at all. By default, this will not work, because it requires the "sync" feature in the zot registry config to be enabled.

Sync is disabled by default, because zot can be aggressive about its sync policy — especially docker.io might hit you with a rate limit. However, with internal private registries, this feature can be enabled.

### Preload

The [easykube.preload(..)](../js_reference/easykube/#preload) function is the default mode of getting images from the outside world into the local registry. It first pulls a source image, re-tags it, and pushes it to the local registry.

If the images are not needed on your host machine (in the Docker image cache — `docker images -a`), then use the skopeo method described below.

### Skopeo

To load images directly into the local registry, use [easykube.skopeoPreload(..)](../js_reference/easykube/#skopeoPreload) — this requires the skopeo tool to be installed.

## What happens during addon installation

The installation process of an addon is outlined in the diagram below. You tell Easykube what to do, and it will orchestrate the tooling for you.

*outline of adding an addon*

![Outline of adding an addon](../images/addon-installation.svg)