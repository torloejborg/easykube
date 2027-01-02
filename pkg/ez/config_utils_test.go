package ez_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/afero"
	"github.com/torloejborg/easykube/pkg/core"
	"github.com/torloejborg/easykube/pkg/ez"
	"github.com/torloejborg/easykube/pkg/textutils"
	"github.com/torloejborg/easykube/test"
)

func initConfigTests(t *testing.T) *core.Ek {

	osd := test.CreateOsDetailsMock(t)
	osd.EXPECT().GetEasykubeConfigDir().Return("/home/some-user/.config", nil).AnyTimes()
	osd.EXPECT().GetUserHomeDir().Return("/home/some-user", nil).AnyTimes()

	ek := &core.Ek{
		OsDetails: osd,
		Fs:        afero.NewMemMapFs(),
	}
	ek.Utils = ez.NewUtils(ek)
	ek.Config = ez.NewEasykubeConfig(ek)
	_ = ek.Config.MakeConfig()

	ek.AddonReader, _ = ez.NewAddonReader(ek)
	ek.ClusterUtils, _ = ez.NewClusterUtils(ek)
	ek.Utils = ez.NewUtils(ek)

	return ek
}

func TestMakeDefaultConfig(t *testing.T) {
	ek := initConfigTests(t)
	cfgdir, _ := ek.OsDetails.GetEasykubeConfigDir()
	homeDir, _ := ek.OsDetails.GetUserHomeDir()

	exists := ek.Utils.FileOrDirExists(filepath.Join(cfgdir, "config.yaml"))
	if !exists {
		t.Errorf("expected easykube config file to exist")
	}

	data, err := ek.Config.LoadConfig()
	if err != nil {
		panic(err)
	}

	if data.AddonDir != filepath.Join(homeDir, "addons") {
		t.Errorf("expected addons dir to be ./addons")
	}

	if data.ImagePlatform != "" {
		t.Errorf("expected image-platform to be empty by default, got %q", data.ImagePlatform)
	}

}

func TestLoadDefaultConfigWithPrivateRegistries(t *testing.T) {
	ek := initConfigTests(t)

	// use config with private registries enabled
	cfg := textutils.TrimMargin(`
	|easykube:
	|  addon-root: /home/tor/code/research/easykube-addons
	|  config-dir: /home/tor/.config/easykube
	|  persistence-dir: /home/tor/.config/easykube/persistence
	|  container-runtime: docker
	|  mirror-registries:
	|   - registry-url: https://foo.com
	|     username: userkey1
	|     password: passkey1
	|   - registry-url: https://bar.com
	|     username: userkey2
	|     password: passkey2
	`, "|")

	f, _ := ek.Fs.OpenFile(ek.Config.PathToConfigFile(), os.O_TRUNC|os.O_WRONLY, os.ModePerm)
	_, _ = f.WriteString(cfg)

	exists := ek.Utils.FileOrDirExists(ek.Config.PathToConfigFile())
	if !exists {
		t.Errorf("expected easykube config file to exist")
	}

	data, err := ek.Config.LoadConfig()
	if err != nil {
		panic(err)
	}

	reg1 := data.MirrorRegistries[0]
	reg2 := data.MirrorRegistries[1]

	if reg1.RegistryUrl != "https://foo.com" {
		t.Errorf("expected https://foo.com got %s", reg1.RegistryUrl)
	}

	if reg2.RegistryUrl != "https://bar.com" {
		t.Errorf("expected https://bar.com got %s", reg2.RegistryUrl)
	}

}

var filesExist = []struct {
	file   string
	exists bool
}{
	{"config.yaml", true},
	{"localtest.me.crt", true},
	{"localtest.me.key", true},
	{"persistence", false},
	{"easykube-cluster.yaml", false},
}

func TestVerifyConfigurationFilesCopiedToConfigDir(t *testing.T) {
	ek := initConfigTests(t)
	cfgdir, _ := ek.OsDetails.GetEasykubeConfigDir()

	for _, tt := range filesExist {
		t.Run(tt.file, func(t *testing.T) {
			found := ek.Utils.FileOrDirExists(filepath.Join(cfgdir, tt.file))
			if found != tt.exists {
				t.Errorf("expected file %v file to exist in %v, was %v", tt.file, cfgdir, found)
			}
		})
	}
}

func TestZotConfigGeneration(t *testing.T) {
	ek := initConfigTests(t)

	cfg := &core.EasykubeConfigData{
		AddonDir:          "",
		PersistenceDir:    "",
		ConfigurationDir:  "",
		ContainerRuntime:  "",
		ConfigurationFile: "",
		MirrorRegistries: []core.MirrorRegistry{
			{
				RegistryUrl: "https://foo.com",
				UserKey:     "none",
				PasswordKey: "nil",
			},
			{
				RegistryUrl: "https://bar.com",
			},
			{
				RegistryUrl: "https://secret-registry.com",
				UserKey:     "xxxxx",
				PasswordKey: "********",
			},
		},
	}

	if err := ek.Config.GenerateZotRegistryConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if err := ek.Config.GenerateZotRegistryCredentials(cfg); err != nil {
		t.Fatal(err)
	}

	fmt.Println("done")
}
