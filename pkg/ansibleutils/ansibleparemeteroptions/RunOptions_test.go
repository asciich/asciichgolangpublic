package ansibleparemeteroptions_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/ansibleutils/ansibleparemeteroptions"
)

func TestRunOptions_DeepCopy(t *testing.T) {
	t.Run("nil returns nil", func(t *testing.T) {
		var original *ansibleparemeteroptions.RunOptions

		copy := original.DeepCopy()

		require.Nil(t, copy)
	})

	t.Run("empty options", func(t *testing.T) {
		original := &ansibleparemeteroptions.RunOptions{}

		copy := original.DeepCopy()

		require.NotNil(t, copy)
		require.EqualValues(t, *original, *copy)
	})

	t.Run("copying an empty struct with nil Tags keeps Tags nil", func(t *testing.T) {
		original := &ansibleparemeteroptions.RunOptions{}

		copy := original.DeepCopy()

		require.Nil(t, copy.Tags)
	})

	t.Run("values are copied", func(t *testing.T) {
		original := &ansibleparemeteroptions.RunOptions{
			PlaybookPath:          "/path/to/playbook.yml",
			Limit:                 "myGroup",
			Tags:                  []string{"tagA", "tagB"},
			RemoteUser:            "myUser",
			AnsibleVirtualenvPath: "/path/to/virtualenv",
			AnsibleInventoryPath:  "/path/to/inventory",
			KeepTemporaryPlaybook: true,
		}

		copy := original.DeepCopy()

		require.EqualValues(t, *original, *copy)
	})

	t.Run("modifying the copy does not change the original", func(t *testing.T) {
		original := &ansibleparemeteroptions.RunOptions{
			PlaybookPath:          "/path/to/playbook.yml",
			Limit:                 "myGroup",
			Tags:                  []string{"tagA", "tagB"},
			RemoteUser:            "myUser",
			AnsibleVirtualenvPath: "/path/to/virtualenv",
			AnsibleInventoryPath:  "/path/to/inventory",
			KeepTemporaryPlaybook: false,
		}

		copy := original.DeepCopy()

		copy.PlaybookPath = "modified"
		copy.Limit = "modified"
		copy.Tags[0] = "modified"
		copy.Tags = append(copy.Tags, "added")
		copy.RemoteUser = "modified"
		copy.AnsibleVirtualenvPath = "modified"
		copy.AnsibleInventoryPath = "modified"
		copy.KeepTemporaryPlaybook = true

		require.EqualValues(t, "/path/to/playbook.yml", original.PlaybookPath)
		require.EqualValues(t, "myGroup", original.Limit)
		require.EqualValues(t, []string{"tagA", "tagB"}, original.Tags)
		require.EqualValues(t, "myUser", original.RemoteUser)
		require.EqualValues(t, "/path/to/virtualenv", original.AnsibleVirtualenvPath)
		require.EqualValues(t, "/path/to/inventory", original.AnsibleInventoryPath)
		require.False(t, original.KeepTemporaryPlaybook)
	})

	t.Run("modifying the original does not change the copy", func(t *testing.T) {
		original := &ansibleparemeteroptions.RunOptions{
			PlaybookPath: "/path/to/playbook.yml",
			Tags:         []string{"tagA", "tagB"},
		}

		copy := original.DeepCopy()

		original.PlaybookPath = "modified"
		original.Tags[1] = "modified"

		require.EqualValues(t, "/path/to/playbook.yml", copy.PlaybookPath)
		require.EqualValues(t, []string{"tagA", "tagB"}, copy.Tags)
	})

	t.Run("copy of a copy is independent", func(t *testing.T) {
		original := &ansibleparemeteroptions.RunOptions{
			Tags: []string{"tagA"},
		}

		firstCopy := original.DeepCopy()
		secondCopy := firstCopy.DeepCopy()

		secondCopy.Tags[0] = "modified"

		require.EqualValues(t, []string{"tagA"}, firstCopy.Tags)
		require.EqualValues(t, []string{"tagA"}, original.Tags)
	})
}
