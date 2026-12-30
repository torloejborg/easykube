package cmd

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/torloejborg/easykube/pkg/constants"
	"github.com/torloejborg/easykube/pkg/core"
	"github.com/torloejborg/easykube/pkg/textutils"
)

// a task failure was reported inline by the spinner observer under the failed
// task line, so Execute must not print it a second time; every other error
// prints once here
func TestReportRootError(t *testing.T) {
	var buf bytes.Buffer
	printer := textutils.NewPrinter(&buf)

	taskErr := &core.TaskError{Description: "patch coreDNS", Err: errors.New("exit status 1")}
	reportRootError(taskErr, printer)
	if buf.String() != "" {
		t.Errorf("task error printed twice:\n%s", buf.String())
	}

	reportRootError(errors.New("no configuration detected"), printer)
	if !strings.Contains(buf.String(), "no configuration detected") {
		t.Errorf("missing the plain error:\n%s", buf.String())
	}
}

func TestRootConsoleFlags(t *testing.T) {
	for _, name := range []string{constants.FlagNoColor, constants.FlagNoSpinner} {
		if rootCmd.PersistentFlags().Lookup(name) == nil {
			t.Errorf("persistent flag --%s is not registered", name)
		}
	}
}
