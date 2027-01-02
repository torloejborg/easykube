package ez

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/gookit/config/v2"
	"github.com/gookit/config/v2/yaml"
	"github.com/spf13/afero"
	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
	"github.com/torloejborg/easykube/pkg/resources"
)

type EasykubeConfig struct {
	ek            *core.Ek
	ConfigDirName string
	UserConfigDir string
}

func NewEasykubeConfig(ek *core.Ek) core.IEasykubeConfig {
	return &EasykubeConfig{
		ek: ek,
	}
}

func (ec *EasykubeConfig) HasConfiguration() bool {
	_, err := ec.LoadConfig()
	return err == nil
}

// LaunchEditor opens config in the given editor program.
func (ec *EasykubeConfig) LaunchEditor(config, editor string) error {
	visual, err := exec.LookPath(editor)
	if err != nil {
		return fmt.Errorf("editor %q not found on PATH: %w", editor, err)
	}

	cmd := exec.Command(visual, config)
	cmd.Stdout = os.Stdout
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to open your editor (%s): %w", editor, err)
	}

	return nil
}

func (ec *EasykubeConfig) PathToConfigFile() string {

	configDir, _ := ec.ek.OsDetails.GetEasykubeConfigDir()
	return filepath.Join(configDir, "config.yaml")
}

func (ec *EasykubeConfig) LoadConfig() (*core.EasykubeConfigData, error) {

	config.ClearAll()
	// config.ParseEnv: will parse env var in string value. eg: shell: ${SHELL}
	config.WithOptions(config.ParseEnv)

	// add driver for support yaml content
	config.AddDriver(yaml.Driver)

	data, err := ec.ek.Utils.ReadFileToBytes(ec.PathToConfigFile())
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", ec.PathToConfigFile(), err)
	}

	err = config.LoadSources("yaml", data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", ec.PathToConfigFile(), err)
	}

	easykube := &core.EasykubeConfigData{}
	err = config.BindStruct("easykube", easykube)

	if err != nil {
		return nil, fmt.Errorf("failed to bind the easykube configuration stanza: %w", err)
	}

	return easykube, nil
}

func (ec *EasykubeConfig) EditConfig() error {
	editor := os.Getenv("VISUAL")
	if len(editor) == 0 {
		return errors.New("VISUAL environment variable not set, set it to your editor of choice")
	}

	cfgFile := ec.PathToConfigFile()
	if _, err := ec.ek.Fs.Stat(cfgFile); err != nil {
		return errors.New("nothing to edit. create a default with config --use-defaults, or config")
	}

	return ec.LaunchEditor(cfgFile, editor)
}

func (ec *EasykubeConfig) CopyConfigResources() error {

	easykubeConfigDir, err := ec.ek.OsDetails.GetEasykubeConfigDir()
	if err != nil {
		return err
	}

	if err := ec.ek.Fs.MkdirAll(easykubeConfigDir, os.ModePerm); err != nil {
		return err
	}

	userHomeDir, err := ec.ek.OsDetails.GetUserHomeDir()
	if err != nil {
		return err
	}

	for _, cert := range []string{"localtest.me.crt", "localtest.me.ca.crt", "localtest.me.key"} {
		if err := ec.ek.Utils.CopyResourceToConfigDir("cert/"+cert, cert); err != nil {
			return err
		}
	}

	// Make podman aware of a selfsigned certificate
	certData, err := resources.AppResources.ReadFile("data/cert/localtest.me.ca.crt")
	if err != nil {
		return err
	}

	certDestDir := filepath.Join(userHomeDir, ".config", "containers", "certs.d", constants.LocalRegistry)
	if err := ec.ek.Fs.MkdirAll(certDestDir, os.ModePerm); err != nil {
		return err
	}
	cert := filepath.Join(certDestDir, "ca.crt")
	if err := ec.ek.Utils.SaveFileByte(certData, cert); err != nil {
		return err
	}

	return nil
}

func (ec *EasykubeConfig) MakeConfig() error {

	userHomeDir, err := ec.ek.OsDetails.GetUserHomeDir()
	if err != nil {
		return err
	}
	configurationDir, err := ec.ek.OsDetails.GetEasykubeConfigDir()
	if err != nil {
		return err
	}

	pathToConfigFile := ec.PathToConfigFile()

	if err := ec.CopyConfigResources(); err != nil {
		return err
	}

	modelData := core.EasykubeConfigData{
		AddonDir:         filepath.Join(userHomeDir, "addons"),
		ConfigurationDir: configurationDir,
		PersistenceDir:   filepath.Join(configurationDir, "persistence"),
		ContainerRuntime: "docker",
		MirrorRegistries: []core.MirrorRegistry{
			{
				RegistryUrl: "https://registry-1.docker.io",
			},
			{
				RegistryUrl: "https://ghcr.io",
			},
			{
				RegistryUrl: "https://quay.io",
			},
			{
				RegistryUrl: "https://registry.k8s.io",
			},
		},
	}

	file, err := ec.ek.Fs.Create(pathToConfigFile)
	if err != nil {
		return err
	}

	configData, err := resources.AppResources.ReadFile("data/config.template")
	if err != nil {
		return err
	}

	templ, err := template.New("config").Parse(string(configData))
	if err != nil {
		return err
	}

	buf := &bytes.Buffer{}

	if err := templ.Execute(buf, modelData); err != nil {
		return err
	}

	if _, err := file.WriteString(buf.String()); err != nil {
		return err
	}

	if err := ec.GenerateZotRegistryConfig(&modelData); err != nil {
		return err
	}

	return ec.GenerateZotRegistryCredentials(&modelData)
}

func (ec *EasykubeConfig) WriteConfig(cfg *core.EasykubeConfigData) error {
	configData, err := resources.AppResources.ReadFile("data/config.template")
	if err != nil {
		return err
	}

	templ, err := template.New("config").Parse(string(configData))
	if err != nil {
		return err
	}

	buf := &bytes.Buffer{}

	if err := templ.Execute(buf, cfg); err != nil {
		return err
	}

	if !ec.ek.Utils.FileOrDirExists(cfg.ConfigurationDir) {
		if err := ec.ek.Fs.MkdirAll(cfg.ConfigurationDir, 0o755); err != nil {
			return err
		}
	}

	file, err := ec.ek.Fs.OpenFile(cfg.ConfigurationFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err := file.WriteString(buf.String()); err != nil {
		return err
	}

	return nil
}

func searchInFile(source afero.File, searchFor []string) (int, error) {
	matches := 0

	scanner := bufio.NewScanner(source)
	for scanner.Scan() {
		line := scanner.Text()
		for _, search := range searchFor {
			if strings.Contains(line, search) {
				matches = matches + 1
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return matches, err
	}

	return matches, nil
}

// ensureRegularFile removes dest when it exists but is not a regular file.
// Docker creates missing bind-mount sources as directories; this repairs
// such paths so configuration files can be written again.
func (ec *EasykubeConfig) ensureRegularFile(dest string) error {
	stat, err := ec.ek.Fs.Stat(dest)
	if err != nil {
		// does not exist yet, OpenFile with O_CREATE handles it
		return nil
	}
	if !stat.Mode().IsRegular() {
		return ec.ek.Fs.RemoveAll(dest)
	}
	return nil
}

// IsZotConfigInSync return false if config and zot-config has drifted
func (ec *EasykubeConfig) IsZotConfigInSync(configData *core.EasykubeConfigData) (bool, error) {

	configDir, err := ec.ek.OsDetails.GetEasykubeConfigDir()
	if err != nil {
		return false, err
	}

	// if the zot-config is not generated yet, return false
	if _, err := ec.ek.Fs.Stat(filepath.Join(configDir, constants.ZotConfig)); err != nil {
		return false, nil
	}

	// registries & credentials
	registries := make([]string, 0)
	credentials := make([]string, 0)

	for _, reg := range configData.MirrorRegistries {
		registries = append(registries, reg.RegistryUrl)

		// GenerateZotRegistryCredentials writes an entry for every registry
		// with a password, so the sync check must count the same set
		if reg.PasswordKey != "" {
			credentials = append(credentials, reg.RegistryUrl)
		}
	}

	// config
	zotConfig, err := ec.ek.Fs.Open(filepath.Join(configDir, constants.ZotConfig))
	if err != nil {
		return false, fmt.Errorf("failed to open %s: %w", constants.ZotConfig, err)
	}
	defer zotConfig.Close()

	zotCredentials, err := ec.ek.Fs.Open(filepath.Join(configDir, constants.ZotCredentials))
	if err != nil {
		return false, fmt.Errorf("failed to open %s: %w", constants.ZotCredentials, err)
	}
	defer zotCredentials.Close()

	configMatches, err := searchInFile(zotConfig, []string{"urls"})
	if err != nil {
		return false, err
	}
	credentialMatches, err := searchInFile(zotCredentials, credentials)
	if err != nil {
		return false, err
	}

	inSync := len(registries) == configMatches && len(credentials) == credentialMatches

	return inSync, nil
}

func (ec *EasykubeConfig) GenerateZotRegistryConfig(cfg *core.EasykubeConfigData) error {

	if len(cfg.MirrorRegistries) == 0 {
		return nil
	}

	// each mirror registry becomes one zot sync entry: a urls block with
	// on-demand pull through caching, joined into the template's registries
	// array below
	zotRegistry := `
	      {
	        "urls": [
   	          "%s"
	         ],
	         "onDemand": true,
	         "content": [{"prefix": "**"}]
	      }`

	registries := make([]string, 0, len(cfg.MirrorRegistries))
	for _, reg := range cfg.MirrorRegistries {
		registries = append(registries, fmt.Sprintf(zotRegistry, reg.RegistryUrl))
	}

	configTemplate, err := resources.AppResources.ReadFile("data/zot-config.json.template")
	if err != nil {
		return err
	}
	templ, err := template.New("zot-config").Funcs(template.FuncMap{
		"join": strings.Join, // Add strings.Join as a helper
	}).Parse(string(configTemplate))
	if err != nil {
		return err
	}

	buf := &bytes.Buffer{}

	if err := templ.Execute(buf, registries); err != nil {
		return err
	}

	configDir, _ := ec.ek.OsDetails.GetEasykubeConfigDir()
	zotconfig := filepath.Join(configDir, constants.ZotConfig)

	if err := ec.ensureRegularFile(zotconfig); err != nil {
		return err
	}

	file, err := ec.ek.Fs.OpenFile(zotconfig, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err := file.WriteString(buf.String()); err != nil {
		return err
	}

	return nil
}

func (ec *EasykubeConfig) GenerateZotRegistryCredentials(cfg *core.EasykubeConfigData) error {

	if len(cfg.MirrorRegistries) == 0 {
		return nil
	}

	mirrorsWithCredentials := make([]core.MirrorRegistry, 0)

	for _, reg := range cfg.MirrorRegistries {
		if reg.PasswordKey != "" {
			mirrorsWithCredentials = append(mirrorsWithCredentials, reg)
		}
	}

	configTemplate, err := resources.AppResources.ReadFile("data/zot-credentials.json.template")
	if err != nil {
		return err
	}
	templ, err := template.New("zot-credentials").Funcs(template.FuncMap{
		"sub": func(a, b int) int { return a - b }, // Add the sub function
	}).Parse(string(configTemplate))
	if err != nil {
		return err
	}

	buf := &bytes.Buffer{}
	if err := templ.Execute(buf, mirrorsWithCredentials); err != nil {
		return err
	}

	configDir, _ := ec.ek.OsDetails.GetEasykubeConfigDir()
	zotCredentials := filepath.Join(configDir, constants.ZotCredentials)

	if err := ec.ensureRegularFile(zotCredentials); err != nil {
		return err
	}

	file, err := ec.ek.Fs.OpenFile(zotCredentials, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err := file.WriteString(buf.String()); err != nil {
		return err
	}

	return nil
}
