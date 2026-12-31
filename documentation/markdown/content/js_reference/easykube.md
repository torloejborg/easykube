---
title: "Easykube API Reference"
description: "The easykube addon API, available to addon scripts and the REPL as the global easykube"
weight: 51
---

## Easykube

the easykube addon API, available to addon scripts and the REPL as the global easykube

<a id="addonDir"></a>

### addonDir

Gets the directory of the current addon being evaluated.

```typescript
addonDir(): string
```

**Returns** — absolute path to the addon directory

<a id="addonDirForName"></a>

### addonDirForName

Gets the directory of the current addon being evaluated. When an addon name is supplied, the directory of that addon is returned instead, or an empty string if the addon does not exist

```typescript
addonDirForName(addon: string): string
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `addon` | `string` | name of another addon whose directory should be returned |

**Returns** — absolute path to the addon directory

<a id="thenApply"></a>

### thenApply

Applies a single yaml resource with kubectl

```typescript
thenApply(manifest: string): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `manifest` | `string` | The yaml file to apply the path must be relative to the executing addon script |

<a id="config"></a>

### config

Returns the loaded easykube configuration as a plain object, the same configuration used by the easykube commandline

```typescript
config(): object
```

**Returns** — the easykube configuration, keys such as addon-root, config-dir, persistence-dir and mirror-registries

<a id="copyFile"></a>

### copyFile

Copies a local file to a container in a pod. This is done by best effort. A pod can have many containers. If two (or more) containers exist which matches the partial container name, the first becomes the target. Limitation; The destination MUST be aimed at a deployment, you cannot target a bare container. This is why you must specify a deployment name. Also tar must be available in the container.

```typescript
copyFile(deployment: string, namespace: string, container: string, source: string, destination: string): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `deployment` | `string` | Name of deployment |
| `namespace` | `string` | Where the target deployment lives |
| `container` | `string` | A partial name of the target container |
| `source` | `string` | Source file, relative to the *.ek.js module definition |
| `destination` | `string` | Destination file in container, destination must be writeable |

<a id="createSecret"></a>

### createSecret

Creates a secret in a given namespace

```typescript
createSecret(namespace: string, name: string, data: Record<string, string>): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `namespace` | `string` | target namespace for secret |
| `name` | `string` | name of secret |
| `data` | `Record<string, string>` | the secret as key/value pairs |

<a id="exec"></a>

### exec

Runs a command on the host OS and returns a result object with onSuccess and onFail callbacks. The command must be resolvable on the PATH

```typescript
exec(command: string, args: string[]): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `command` | `string` | the command to execute |
| `args` | `string[]` | arguments passed to the command |

**Returns** — the result object with onSuccess(fn) and onFail(fn) callbacks, the combined stdout and stderr is passed to the callback

<a id="env"></a>

### env

Fetch the value of an environment variable

```typescript
env(key: string): string
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `key` | `string` | name of environment variable |

**Returns** — the value of the environment variable, or null when it is not set

<a id="kustomize"></a>

### kustomize

Runs kustomize build for this addon, its output is saved to .out.yaml in the addon directory

```typescript
kustomize(): this
```

<a id="getSecret"></a>

### getSecret

Reads a secret by name in a given namespace

```typescript
getSecret(namespace: string, name: string): Record<string, string>
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `namespace` | `string` | where to read the secret from |
| `name` | `string` | name of secret |

**Returns** — The secret returned as a map or undefined if not found

<a id="checkout"></a>

### checkout

Runs git operations; clone, check out and pull

```typescript
checkout(repo: string, branch: string, destination: string): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `repo` | `string` | source or remote repository |
| `branch` | `string` | which branch to checkout |
| `destination` | `string` | target directory for checkout, relative to the current addon |

<a id="sparseCheckout"></a>

### sparseCheckout

sparse clones a git repo

```typescript
sparseCheckout(repo: string, branch: string, source: string[], destination: string): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `repo` | `string` | source or remote repository |
| `branch` | `string` | which branch to check out |
| `source` | `string[]` | a list of directories which makes a checkout 'view' |
| `destination` | `string` | target directory for checkout, relative to the current addon |

<a id="helmTemplate"></a>

### helmTemplate

Renders a Helm chart and writes the output to file

```typescript
helmTemplate(chart: string, values: string, destination: string, namespace?: string, releaseName?: string): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `chart` | `string` | path to the chart directory, relative to the addon directory unless absolute |
| `values` | `string` | a values file to use, relative to the addon directory |
| `destination` | `string` | output file for the rendered manifests, relative to the addon directory |
| `namespace` (optional) | `string` | destination namespace in the cluster, defaults to 'default' when not specified |
| `releaseName` (optional) | `string` | sets the release name in the templated output, omitted when not specified |

<a id="http"></a>

### http

Performs an http request and returns a result object with onSuccess and onFail callbacks. onSuccess is invoked for 2xx responses, onFail for anything else or on transport errors

```typescript
http(url: string, method?: string, headers?: Record<string, string>, body?: string): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `url` | `string` | the url to request |
| `method` (optional) | `string` | the http method, defaults to GET |
| `headers` (optional) | `Record<string, string>` | request headers |
| `body` (optional) | `string` | the request body |

**Returns** — the result object with onSuccess(fn) and onFail(fn) callbacks, the response body is passed to the callback

<a id="kv"></a>

### kv

Use in conjunction with the commandline -kv argument(s)

```typescript
kv(key: string): string
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `key` | `string` | The key specified on the commandline |

**Returns** — the value of the key, or undefined when the key is not present in the -kv input

<a id="preload"></a>

### preload

preloads images

```typescript
preload(map: Record<string, string>): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `map` | `Record<string, string>` | key is source image, value is destination to push to the local registry |

<a id="processExternalSecrets"></a>

### processExternalSecrets

Post-processes external secrets from the External Secret Operator (ESO). The secret data is sourced from the source map, transformed and created as regular kubernetes secrets in the given namespace

```typescript
processExternalSecrets(source: Record<string, Record<string, string>>, namespace: string, manifest: string): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `source` | `Record<string, Record<string, string>>` | a structure as a source for generated secrets, keyed by addon name |
| `namespace` | `string` | the namespace where the generated secrets are created |
| `manifest` | `string` | a specific rendered manifest to process, relative to the addon directory, defaults to .out.yaml |

<a id="restartDeployment"></a>

### restartDeployment

restarts a given deployment

```typescript
restartDeployment(name: string, namespace: string): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `name` | `string` | name of the deployment |
| `namespace` | `string` | namespace of the deployment |

<a id="runCommand"></a>

### runCommand

runs a command in a container

```typescript
runCommand(deployment: string, namespace: string, command: string, args: string[]): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `deployment` | `string` | the deployment whose pod should be targeted, matched as a partial name |
| `namespace` | `string` | namespace of the deployment |
| `command` | `string` | the command to run |
| `args` | `string[]` | arguments passed to the command |

**Returns** — an object with onSuccess and onFail callbacks; undefined when no pod matching the deployment is found

<a id="skopeoPreload"></a>

### skopeoPreload

Runs the skopeo tool to copy an image from source to destination, typically to the local registry

this saves bandwidth, and will make subsequent installations faster, unlike preload, source images

are not stored in your docker context, thus saving disk-space

```typescript
skopeoPreload(images: Record<string, string>): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `images` | `Record<string, string>` | map of images |

<a id="waitForCRD"></a>

### waitForCRD

Waits until a custom resource definition appears in the cluster. (Operators exemplifies this issue, it can take some time for an operator to apply its own resources)

```typescript
waitForCRD(group: string, version: string, kind: string, timeout: number): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `group` | `string` | group name of crd |
| `version` | `string` | version of the crd |
| `kind` | `string` | type of crd |
| `timeout` | `number` | seconds to wait before timeout |

<a id="waitForDeployment"></a>

### waitForDeployment

Wait for some deployment to become ready, times out after 1 minute

```typescript
waitForDeployment(deployment: string, namespace: string): this
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `deployment` | `string` | a deployment name |
| `namespace` | `string` | namespace of deployment |

## Utils

the easykube utility API, available to addon scripts and the REPL as the global utils

<a id="uuid"></a>

### uuid

generate a random v4 uuid

```typescript
uuid(): string
```

**Returns** — the random uuid
