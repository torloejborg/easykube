/**
 * Defines semver constraint for the easykube go-binary, patch versions are free to roll.
 * The go binary will extract this, and compare it to its own version, if there is a version
 * mismatch, the status command will complain.
 */
EASYKUBE_BINARY_COMPAT="~3.0";

const registry_host = "registry.localtest.me:5001";

// newline at end-of-file is needed
