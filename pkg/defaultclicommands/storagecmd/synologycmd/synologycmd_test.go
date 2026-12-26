package synologycmd_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/storagecmd"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/storagecmd/synologycmd"
)

func Test_NewSynologyCmd(t *testing.T) {
	t.Run("name", func(t *testing.T) {
		cmd := synologycmd.NewSynologyCmd()
		require.EqualValues(t, "synology", cmd.Name())
	})

	t.Run("nas get-version is available", func(t *testing.T) {
		cmd := synologycmd.NewSynologyCmd()

		subCommand, _, err := cmd.Find([]string{"nas", "get-version"})
		require.NoError(t, err)
		require.EqualValues(t, "get-version", subCommand.Name())
	})

	t.Run("synology is registered in the storage command", func(t *testing.T) {
		cmd := storagecmd.NewStorageCmd()

		subCommand, _, err := cmd.Find([]string{"synology", "nas", "get-version"})
		require.NoError(t, err)
		require.EqualValues(t, "get-version", subCommand.Name())
	})
}
