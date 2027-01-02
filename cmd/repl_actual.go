package cmd

import (
	"github.com/torloejborg/easykube/pkg/core"
	"github.com/torloejborg/easykube/pkg/repl"
)

func replActual(ek *core.Ek) error {
	session, err := repl.New(ek, repl.Options{})
	if err != nil {
		return err
	}
	return session.Run()
}
