package ez

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
)

type ExternalToolsImpl struct {
	ek *core.Ek
}

func NewExternalTools(ek *core.Ek) core.IExternalTools {
	return &ExternalToolsImpl{ek: ek}
}

func (eti *ExternalToolsImpl) KustomizeBuild(dir string) (string, error) {

	args := []string{
		"build",
		"-enable-helm",
		"--enable-alpha-plugins",
		"--enable-exec", dir}

	outCmd := fmt.Sprintf("%s %s", constants.KustomizeBinary, strings.Join(args, " "))

	if eti.ek.CommandContext.IsVerbose() {
		eti.ek.Printer.FmtVerbose(outCmd)
	}

	target := filepath.Join(dir, constants.KustomizeTargetOutput)

	if eti.ek.CommandContext.IsDryRun() {
		eti.ek.Printer.FmtDryRun(outCmd)
		return target, nil
	}

	stdout, stderr, err := eti.RunCommand(constants.KustomizeBinary, args...)
	if err != nil {
		return "", fmt.Errorf("kustomize build failed: %w (stderr: %s)", err, strings.TrimSpace(stderr))
	}

	if err := os.WriteFile(target, []byte(stdout), 0o644); err != nil {
		return "", fmt.Errorf("failed to write kustomize output %s: %w", target, err)
	}

	return target, nil
}

func (eti *ExternalToolsImpl) ApplyYaml(yamlFile string) error {

	args := []string{"apply", "-f", yamlFile}
	outCmd := fmt.Sprintf("%s %s", constants.KubectlBinary, strings.Join(args, " "))

	if eti.ek.CommandContext.IsDryRun() {
		eti.ek.Printer.FmtDryRun(outCmd)
		return nil
	}

	if eti.ek.CommandContext.IsVerbose() {
		eti.ek.Printer.FmtVerbose(outCmd)
	}

	stdout, stderr, err := eti.RunCommand(constants.KubectlBinary, args...)
	if err != nil {
		return fmt.Errorf("%s failed: %w (stderr: %s, stdout: %s)",
			constants.KubectlBinary, err, strings.TrimSpace(stderr), strings.TrimSpace(stdout))
	}

	return nil
}

func (eti *ExternalToolsImpl) DeleteYaml(yamlFile string) error {

	cmd := constants.KubectlBinary
	args := []string{"delete", "-f", yamlFile}
	cmdStr := fmt.Sprintf("%s %s", cmd, strings.Join(args, " "))

	if eti.ek.CommandContext.IsVerbose() {
		eti.ek.Printer.FmtVerbose(cmdStr)
	}

	if eti.ek.CommandContext.IsDryRun() {
		eti.ek.Printer.FmtDryRun(cmdStr)
		return nil
	}

	_, stderr, err := eti.RunCommand(cmd, args...)
	if err != nil {
		return fmt.Errorf("%s failed: %w (stderr: %s)", cmd, err, strings.TrimSpace(stderr))
	}

	return nil
}

func (eti *ExternalToolsImpl) EnsureLocalContext() error {
	if len(os.Getenv("KUBECONFIG")) == 0 {
		eti.ek.Printer.FmtGreen("Please configure the KUBECONFIG environment variable to include .kube/easykube configuration file")
		fmt.Println()
		eti.ek.Printer.FmtGreen("https://kubernetes.io/docs/concepts/configuration/organize-cluster-access-kubeconfig/#the-kubeconfig-environment-variable")
		fmt.Println()
		eti.ek.Printer.FmtYellow("(The cluster is running, but you cannot manage it yet)")

		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to determine home directory for the kubeconfig hint: %w", err)
		}
		_ = os.Setenv("KUBECONFIG", filepath.Join(home, ".kube", constants.ClusterName))
		return nil
	}

	return eti.SwitchContext(constants.ClusterContext)
}

func (eti *ExternalToolsImpl) SwitchContext(name string) error {
	cmd := constants.KubectlBinary
	args := []string{"config", "use-context", name}
	cmdStr := fmt.Sprintf("%s %s", cmd, strings.Join(args, " "))

	if eti.ek.CommandContext.IsDryRun() {
		eti.ek.Printer.FmtDryRun(cmdStr)
		return nil
	}

	if eti.ek.CommandContext.IsVerbose() {
		eti.ek.Printer.FmtVerbose(cmdStr)
	}

	_, stderr, err := eti.RunCommand(cmd, args...)
	if err != nil {
		return fmt.Errorf("%s failed: %w (stderr: %s)", cmd, err, strings.TrimSpace(stderr))
	}
	eti.ek.Printer.FmtGreen("operating in context '%s'", name)

	return nil
}

func (eti *ExternalToolsImpl) RunCommand(name string, args ...string) (stdout string, stderr string, err error) {
	var outBuf, errBuf bytes.Buffer

	cmd := exec.Command(name, args...)
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	err = cmd.Run()
	if err != nil {
		return outBuf.String(), errBuf.String(), err
	}

	return outBuf.String(), errBuf.String(), nil
}
