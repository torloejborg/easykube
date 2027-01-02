package ez

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/torloejborg/easykube/pkg/core"
	"github.com/torloejborg/easykube/pkg/resources"
)

type SkaffoldImpl struct {
	AddonDir string
	ek       *core.Ek
}

func NewSkaffold(ek *core.Ek, addonDir string) core.ISkaffold {
	return &SkaffoldImpl{
		AddonDir: addonDir,
		ek:       ek,
	}
}

type model struct {
	DeploymentName string
}

func (s *SkaffoldImpl) CreateNewAddon(name, dest string) error {

	if err := s.ek.Fs.MkdirAll(filepath.Join(s.AddonDir, dest, name, "manifests"), os.ModePerm); err != nil {
		return fmt.Errorf("failed to create addon directory %s/%s: %w", dest, name, err)
	}

	m := model{DeploymentName: name}

	templates := map[string]string{
		"data/skaffold/manifests/configmap.yaml":  filepath.Join("manifests", "configmap.yaml"),
		"data/skaffold/manifests/deployment.yaml": filepath.Join("manifests", "deployment.yaml"),
		"data/skaffold/manifests/ingress.yaml":    filepath.Join("manifests", "ingress.yaml"),
		"data/skaffold/manifests/service.yaml":    filepath.Join("manifests", "service.yaml"),
		"data/skaffold/ek.js":                     fmt.Sprintf("%s.ek.js", name),
		"data/skaffold/kustomization.yaml":        "kustomization.yaml",
	}

	for src, relDest := range templates {
		rendered, err := s.renderTemplate(src, m)
		if err != nil {
			return err
		}
		if err := s.saveFile(rendered, filepath.Join(s.AddonDir, dest, name, relDest)); err != nil {
			return err
		}
	}

	return nil
}

func (s *SkaffoldImpl) renderTemplate(src string, model any) (string, error) {

	data, err := resources.AppResources.ReadFile(src)
	if err != nil {
		return "", fmt.Errorf("failed to read template %s: %w", src, err)
	}

	templ, err := template.New(src).Parse(string(data))
	if err != nil {
		return "", fmt.Errorf("failed to parse template %s: %w", src, err)
	}

	buf := &bytes.Buffer{}

	if err := templ.Execute(buf, model); err != nil {
		return "", fmt.Errorf("failed to execute template %s: %w", src, err)
	}

	return buf.String(), nil
}

func (s *SkaffoldImpl) saveFile(data string, dest string) error {

	file, err := s.ek.Fs.Create(dest)
	if err != nil {
		return fmt.Errorf("failed to create %s: %w", dest, err)
	}

	if _, err := file.WriteString(data); err != nil {
		return fmt.Errorf("failed to write %s: %w", dest, err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("failed to close %s: %w", dest, err)
	}

	return nil
}
