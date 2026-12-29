let configuration = {}

console.info("B addon is being processed in JS")

easykube.sparseCheckout("git@github.com/torloejborg/easykube-addons","main",["foo","bar"],".maybe-fluxcd-stuff")
