---
title: "FAQ"
description: "Frequently asked questions about Easykube"
weight: 22
---

**Why JavaScript?? I thought this thing was written in Go?**

Easykube is designed to be flexible and used in different contexts with different addon repositories. Easykube defines a core set of utility functions that can be combined in useful ways, using [Goja](https://github.com/dop251/goja), a JavaScript VM for Golang.

**When I try 🖥 `$ easykube boot` it complains about occupied ports, what should I do?**

As the error states, hunt down any services already running on those ports and shut them down. Alternatively, you can comment out or remove the **extraPorts** section in the offending addon.

**Where did all my disk space go?**

Images are cached in the local zot registry. They will exist there and on the Kind control plane. You can delete images in the registry UI, or simply wipe your persistence directory.

**My Easykube addon javascript throws errors, how can I debug what's going on?**

Unfortunately, there is no straightforward way to attach an external debugger to the Goja runtime. Your best option is classic print-line debugging. At least Easykube will tell you which addon is causing the issue.

**Sometimes Easykube fails with an error about 'deployment not ready' when adding something.**

Some workloads simply take longer to become ready; if you are using a machine with constrained resources, this may be an issue. The **waitForDeployment** function times out after 1 minute. In most cases you can just retry. If possible, tweaking or removing readiness/liveness probe thresholds from a deployment may help.

**Easykube claims it's booted, but I can only interact with it using the Easykube CLI tool?**

Check that your [KUBECONFIG environment variable is set correctly](../../gettingstarted/boot/#interact-with-easykube).