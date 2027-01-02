package ez

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"github.com/olekukonko/errors"
	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
	"github.com/torloejborg/easykube/pkg/resources"
	"sigs.k8s.io/kind/pkg/cluster"
	kindexec "sigs.k8s.io/kind/pkg/exec"
)

type ClusterUtils struct {
	EkConfig *core.EasykubeConfigData
	ek       *core.Ek
}

func NewClusterUtils(ek *core.Ek) (core.IClusterUtils, error) {
	cfg, err := ek.Config.LoadConfig()
	if err != nil {
		return nil, err
	}
	return &ClusterUtils{
		EkConfig: cfg,
		ek:       ek,
	}, nil
}

func (u *ClusterUtils) ConfigurationReport(addonList []core.IAddon) (string, error) {

	portTmpl, err := resources.AppResources.ReadFile("data/createreport.template")
	if err != nil {
		return "", fmt.Errorf("failed to read the cluster report template: %w", err)
	}

	sb := new(strings.Builder)
	t, err := template.New("report").Parse(string(portTmpl))
	if err != nil {
		return "", fmt.Errorf("failed to parse the cluster report template: %w", err)
	}

	if err := t.Execute(sb, addonList); err != nil {
		return "", fmt.Errorf("failed to render the cluster report: %w", err)
	}

	return sb.String(), nil
}

func (u *ClusterUtils) CreateKindCluster(modules map[string]core.IAddon) (string, error) {

	// see if the cluster has been created
	search, _ := u.ek.ContainerRuntime.FindContainer(constants.KindContainer)

	addonList := make([]core.IAddon, 0)
	for _, addon := range modules {
		addonList = append(addonList, addon)
	}

	homedir, _ := u.ek.OsDetails.GetUserHomeDir()
	kubeconfigPath := filepath.Join(homedir, ".kube", "easykube")

	if !search.Found {
		var cp *cluster.Provider

		if u.EkConfig.ContainerRuntime == "docker" {
			cp = cluster.NewProvider(cluster.ProviderWithDocker())
		}

		if u.EkConfig.ContainerRuntime == "podman" {
			cp = cluster.NewProvider(cluster.ProviderWithPodman())
		}

		if cp == nil {
			return "", fmt.Errorf("no kind cluster provider for container runtime %q", u.EkConfig.ContainerRuntime)
		}

		configDir, _ := u.ek.OsDetails.GetEasykubeConfigDir()

		cfg, err := u.ek.Config.LoadConfig()
		if err != nil {
			return "", err
		}

		configFile, err := u.RenderToYAML(addonList, cfg)
		if err != nil {
			return "", err
		}

		if err := u.ek.Utils.SaveFile(configFile, filepath.Join(configDir, "easykube-cluster.yaml")); err != nil {
			return "", err
		}

		optNodeImage := cluster.CreateWithNodeImage(constants.KindImage)

		optKubeConfig := cluster.CreateWithKubeconfigPath(kubeconfigPath)
		optConfig := cluster.CreateWithConfigFile(filepath.Join(configDir, "easykube-cluster.yaml"))

		clusterErr := cp.Create(constants.ClusterName, optKubeConfig, optConfig, optNodeImage)
		if clusterErr != nil {

			var runerr *kindexec.RunError
			if errors.As(clusterErr, &runerr) {
				return "", fmt.Errorf("kind cluster creation failed: %s", string(runerr.Output))
			}

			return "", clusterErr
		}

		// initial cluster should be running now
		search, _ = u.ek.ContainerRuntime.FindContainer(constants.KindContainer)

		if search.IsRunning {

			localhostReg := []string{"mkdir", "-p", "/etc/containerd/certs.d/_default"}
			if err := u.ek.ContainerRuntime.Exec(search.ContainerID, localhostReg); err != nil {
				return "", err
			}

			hosts, _ := resources.AppResources.ReadFile("data/cert.d/hosts.toml")
			if err := u.ek.ContainerRuntime.ContainerWriteFile(search.ContainerID, "/etc/containerd/certs.d/_default", "hosts.toml", hosts); err != nil {
				return "", err
			}

		}
	}

	if search.Found && !search.IsRunning {

		err := u.ek.ContainerRuntime.StartContainer(search.ContainerID)
		if err != nil {
			return "", err
		}

	}

	err := u.ek.Kubernetes.WaitForKindClusterReady(kubeconfigPath, 5*time.Minute)
	if err != nil {
		return "", err
	}

	report, err := u.ConfigurationReport(addonList)
	if err != nil {
		return "", err
	}

	return report, nil
}

func (u *ClusterUtils) RenderToYAML(addonList []core.IAddon, config *core.EasykubeConfigData) (string, error) {
	data, err := resources.AppResources.ReadFile("data/cluster_config.template")
	if err != nil {
		return "", fmt.Errorf("failed to read the cluster config template: %w", err)
	}

	x := struct {
		Config    *core.EasykubeConfigData
		AddonList []core.IAddon
	}{Config: config, AddonList: addonList}

	templ, err := template.New("config").Parse(string(data))
	if err != nil {
		return "", fmt.Errorf("failed to parse the cluster config template: %w", err)
	}

	buf := &bytes.Buffer{}

	if err := templ.Execute(buf, x); err != nil {
		return "", fmt.Errorf("failed to render the cluster config: %w", err)
	}

	return buf.String(), nil
}

func (u *ClusterUtils) EnsurePersistenceDirectories() error {

	addons, err := u.ek.AddonReader.GetAddons()
	if err != nil {
		return err
	}

	for _, a := range addons {
		if len(a.GetConfig().ExtraMounts) > 0 {
			mounts := a.GetConfig().ExtraMounts
			for m := range mounts {
				path := filepath.Join(mounts[m].PersistenceDir, mounts[m].HostPath)
				if err := u.ek.Fs.MkdirAll(path, 0o777); err != nil {
					return fmt.Errorf("failed to create persistence directory %s for addon %s: %w", path, a.GetName(), err)
				}
				// chmod may fail on filesystems that do not support it;
				// the directory itself is what matters
				_ = u.ek.Fs.Chmod(path, 0o777)
			}
		}
	}
	return nil
}
