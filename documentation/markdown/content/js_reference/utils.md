---
title: "Utils API Reference"
description: "Utility functions available to addon scripts and the REPL"
weight: 53
---

## Methods / Properties

<a id="newUUID"></a>

### newUUID

Generates a new UUID.

```javascript
newUUID()
```

<a id="sparseCheckout"></a>

### sparseCheckout

Downloads a particular directory from a Git repository.

```javascript
sparseCheckout(repository, branch, directories, destination)
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `repository` | string | the git repository |
| `branch` | string | which branch to check out |
| `directories` | `Array<string>` | which directories in the repository to check out sparsely |
| `destination` | string | directory for checkout |

<a id="checkout"></a>

### checkout

Downloads particular directories from a Git repository.

```javascript
checkout(repository, branch, directories, destination)
```

**Parameters**

| Name | Type | Description |
|---|---|---|
| `repository` | string | the git repository |
| `branch` | string | which branch to check out |
| `directories` | `Array<string>` | which directories in the repository to check out sparsely |
| `destination` | string | directory for checkout |