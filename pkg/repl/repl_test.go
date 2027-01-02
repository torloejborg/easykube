package repl

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/afero"
	mock "github.com/torloejborg/easykube/mock"
	"github.com/torloejborg/easykube/pkg/core"
	"github.com/torloejborg/easykube/pkg/ez"
	"github.com/torloejborg/easykube/pkg/textutils"
	"github.com/torloejborg/easykube/test"
	"go.uber.org/mock/gomock"
)

const addonDir = "/home/some-user/addons"

type harness struct {
	session *Session
	ek      *core.Ek
	out     *bytes.Buffer
	ctl     *gomock.Controller
}

// newTestRepl wires a session over a memory filesystem with the diamond fixture
// addons and feeds in the given stdin; everything runs offline
func newTestRepl(t *testing.T, in string) *harness {
	ctl := gomock.NewController(t)

	ek := &core.Ek{
		Fs:        afero.NewMemMapFs(),
		OsDetails: test.CreateOsDetailsMock(t),
		Printer:   textutils.NewPrinter(),
	}
	ek.Utils = ez.NewUtils(ek)
	ek.Config = ez.NewEasykubeConfig(ek)
	_ = ek.Config.MakeConfig()
	ek.AddonReader, _ = ez.NewAddonReader(ek)
	ek.ClusterUtils, _ = ez.NewClusterUtils(ek)

	cmdCtx := mock.NewMockICobraCommandHelper(ctl)
	cmdCtx.EXPECT().IsDryRun().Return(false).AnyTimes()
	cmdCtx.EXPECT().GetStringFlag(gomock.Any()).Return("").AnyTimes()
	ek.CommandContext = cmdCtx

	test.CopyTestAddonToMemFs("../../test_addons", "diamond", addonDir, ek.Fs)

	out := &bytes.Buffer{}

	session, err := New(ek, Options{
		In:          strings.NewReader(in),
		Out:         out,
		HistoryFile: filepath.Join(t.TempDir(), "history"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return &harness{session: session, ek: ek, out: out, ctl: ctl}
}

func writeAddonFile(t *testing.T, ek *core.Ek, name, script string) {
	t.Helper()
	path := filepath.Join(addonDir, name, name+".ek.js")
	if err := ek.Fs.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := ek.Fs.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(script); err != nil {
		t.Fatal(err)
	}
}
