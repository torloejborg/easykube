package jsutils_test

import (
	"strings"
	"testing"

	mock "github.com/torloejborg/easykube/mock"
	jsutils "github.com/torloejborg/easykube/pkg/js"
	"go.uber.org/mock/gomock"
)

// an explicitly undefined argument used to os.Exit(-1) the whole process; it must
// now surface as a recoverable error through ExecAddonScript
func TestCheckArgs_PanicsInsteadOfExiting(t *testing.T) {

	ctl := gomock.NewController(t)
	ek := SetUpJsTestEnvironment(t, ctl)

	mockCommand := mock.NewMockICobraCommandHelper(ctl)
	mockCommand.EXPECT().IsDryRun().Return(false).AnyTimes()
	mockCommand.EXPECT().GetStringFlag(gomock.Any()).Return("").AnyTimes()

	ek.CommandContext = mockCommand

	script := `easykube.keyValue(undefined)`

	mockAddon := CreateSyntheticAddon(script, ctl)
	jsu := jsutils.NewJsUtils(ek, mockAddon, false)
	err := jsu.ExecAddonScript(mockAddon)

	if err == nil {
		t.Fatal("expected a recovered panic error, got nil")
	}
	if !strings.Contains(err.Error(), "expected 1 arguments") {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(err.Error(), "keyValue") {
		t.Fatalf("error should name the function: %v", err)
	}
}

// the well-formed call still works after the refactor
func TestCheckArgs_AcceptsCompleteCall(t *testing.T) {

	ctl := gomock.NewController(t)
	ek := SetUpJsTestEnvironment(t, ctl)

	mockCommand := mock.NewMockICobraCommandHelper(ctl)
	mockCommand.EXPECT().IsDryRun().Return(false).AnyTimes()
	mockCommand.EXPECT().GetStringFlag(gomock.Any()).Return("hello = world").AnyTimes()

	ek.CommandContext = mockCommand

	script := `
		var v = easykube.keyValue("hello")
		if (v !== "world") {
			throw new Error("expected world, got " + v)
		}
	`

	mockAddon := CreateSyntheticAddon(script, ctl)
	jsu := jsutils.NewJsUtils(ek, mockAddon, false)
	if err := jsu.ExecAddonScript(mockAddon); err != nil {
		t.Fatal(err)
	}
}