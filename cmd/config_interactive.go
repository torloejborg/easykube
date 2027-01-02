package cmd

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/ergochat/readline"
	"github.com/gookit/color"
	"github.com/torloejborg/easykube/pkg/core"
)

type Registry struct {
	URL      string
	Username string
	Password string
}

// prompt asks the user a single question. A readline interrupt (ctrl-c/ctrl-d)
// is reported as a sentinel error so the caller can abandon the session
// quietly instead of printing a failure.
var errPromptInterrupted = errors.New("interrupted")

func prompt(promptMessage, defaultValue string, validate func(string) error) (string, error) {

	_, _ = color.Set(color.White)
	fmt.Printf(" %s\n ", promptMessage)
	_, _ = color.Reset()

	rl, err := readline.New("> ")
	if err != nil {
		return "", fmt.Errorf("failed to initialize readline: %w", err)
	}

	for {
		line, err := rl.ReadLineWithDefault(defaultValue)
		if err != nil {
			//nolint:errorlint // older readline releases report a bare "Interrupt" error
			if errors.Is(err, readline.ErrInterrupt) || err.Error() == "Interrupt" {
				return "", errPromptInterrupted
			}
			return "", fmt.Errorf("failed to read input: %w", err)
		}

		if err := validate(line); err != nil {
			fmt.Println(err.Error())
			fmt.Println()
			continue
		}

		fmt.Println()
		return line, nil
	}
}

func runConfigActualInteractive(ek *core.Ek) error {

	userConfigDir, err := ek.OsDetails.GetEasykubeConfigDir()
	if err != nil {
		return err
	}
	// a first run has no config yet, LoadConfig reports the missing file the
	// same way as a broken one - fall back to defaults either way and let the
	// user type the values in
	loadedCfg, _ := ek.Config.LoadConfig()

	if loadedCfg == nil {
		loadedCfg = &core.EasykubeConfigData{
			AddonDir:          "",
			PersistenceDir:    filepath.Join(userConfigDir, "persistence"),
			ConfigurationDir:  userConfigDir,
			ContainerRuntime:  "docker",
			ConfigurationFile: ek.Config.PathToConfigFile(),
			MirrorRegistries: []core.MirrorRegistry{
				{RegistryUrl: "https://registry-1.docker.io"},
				{RegistryUrl: "https://quay.io"},
				{RegistryUrl: "https://ghcr.io"},
				{RegistryUrl: "https://registry.k8s.io"},
			},
		}
	}

	nopValidator := func(s string) error { return nil }
	yesNoValidator := func(s string) error {
		if s != "y" && s != "n" {
			return errors.New("invalid choice. Please enter 'y' or 'n'")
		}
		return nil
	}

	// Prompt for addon repository path
	addonDir, err := prompt("Enter the path to the addon repository:", loadedCfg.AddonDir, func(s string) error {

		fi, err := ek.Fs.Stat(s)
		if err != nil {
			return err
		}

		if !fi.IsDir() {
			return fmt.Errorf("addon dir %s is not a directory", s)
		}

		// detect addons

		return nil
	})
	if err != nil {
		return err
	}

	// prompt for configuration dir
	configurationDir, err := prompt("Enter the path to the easykube config dir:", loadedCfg.ConfigurationDir, nopValidator)
	if err != nil {
		return err
	}

	// prompt for persistence dir
	persistenceDir, err := prompt("Enter the path to the ek easykube persistence directory:", loadedCfg.PersistenceDir, nopValidator)
	if err != nil {
		return err
	}

	// Prompt for container runtime
	containerRuntime, err := prompt("Which container runtime do you wish to use (docker/podman)", loadedCfg.ContainerRuntime, func(s string) error {
		if s != "docker" && s != "podman" {
			return errors.New("invalid choice. Please enter 'docker' or 'podman'")

		}
		return nil
	})
	if err != nil {
		return err
	}

	// Prompt for private registries
	mirrorReply, err := prompt("Do you wish to configure any mirror registries? (y/n):", "y", yesNoValidator)
	if err != nil {
		return err
	}
	configureRegistries := strings.ToLower(mirrorReply) == "y"

	var registries []core.MirrorRegistry
	if configureRegistries {
		for {
			// Prompt for registry URL
			registryURL, err := prompt("Enter URL of the mirror registry:", "", nopValidator)
			if err != nil {
				return err
			}
			registryUsername, err := prompt(fmt.Sprintf("Username for %s (leave blank for no credentials)", registryURL), "", nopValidator)
			if err != nil {
				return err
			}
			registryPassword, err := prompt(fmt.Sprintf("Password/token for %s (leave blank for no credentials)", registryURL), "", nopValidator)
			if err != nil {
				return err
			}

			registries = append(registries, core.MirrorRegistry{
				RegistryUrl: registryURL,
				UserKey:     registryUsername,
				PasswordKey: registryPassword,
			})

			// Ask if user wants to configure another registry
			another, err := prompt("Do you want to configure another registry? (y/n):", "", yesNoValidator)
			if err != nil {
				return err
			}
			if strings.ToLower(another) != "y" {
				break
			}
		}
	}

	loadedCfg.MirrorRegistries = append(loadedCfg.MirrorRegistries, registries...)

	cfg := &core.EasykubeConfigData{
		AddonDir:          addonDir,
		PersistenceDir:    persistenceDir,
		ConfigurationDir:  configurationDir,
		ContainerRuntime:  containerRuntime,
		ConfigurationFile: ek.Config.PathToConfigFile(),
		MirrorRegistries:  loadedCfg.MirrorRegistries,
	}

	if err := ek.Config.WriteConfig(cfg); err != nil {
		return err
	}

	return nil
}
