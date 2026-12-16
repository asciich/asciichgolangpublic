package nativekubernetes_test

import (
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/kubernetesutils/kindutils"
	"github.com/asciich/asciichgolangpublic/pkg/kubernetesutils/kubernetesparameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/kubernetesutils/nativekubernetes"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
)

func Test_CreateAndDeleteDeployment(t *testing.T) {
	ctx := getCtx()

	// -----
	// Prepare test environment start ...
	const clusterName = kindutils.SharedClusterName

	// Ensure a local kind cluster is available for testing:
	_, err := kindutils.GetOrCreateSharedCluster(ctx)
	require.NoError(t, err)

	config, err := nativekubernetes.GetConfig(ctx, "kind-"+clusterName)
	require.NoError(t, err)

	clientset, err := nativekubernetes.GetClientSetFromRestConfig(ctx, config)
	require.NoError(t, err)

	namespaceName := "test-createanddeletedeployment"
	err = nativekubernetes.CreateNamespace(ctx, clientset, namespaceName)
	require.NoError(t, err)

	// ... prepare test environment finished.
	// -----

	t.Run("happy path", func(t *testing.T) {
		const deploymentName = "testdeployment"

		err = nativekubernetes.DeleteDeployment(ctx, clientset, deploymentName, namespaceName)
		require.NoError(t, err)

		exists, err := nativekubernetes.DeploymentExists(ctx, clientset, deploymentName, namespaceName)
		require.NoError(t, err)
		require.False(t, exists)

		// check if consecutive create, delete, create, delete... works
		for range 3 {
			err = nativekubernetes.CreateDeployment(ctx, clientset, namespaceName, &kubernetesparameteroptions.KubernetesRunCommandOptions{
				DeploymentName: deploymentName,
				Image:          "ubuntu",
				Replicas:       2,
				RunCommandOptions: &parameteroptions.RunCommandOptions{
					Command: []string{"bash", "-c", "sleep 1m"},
				},
			})
			require.NoError(t, err)

			exists, err = nativekubernetes.DeploymentExists(ctx, clientset, deploymentName, namespaceName)
			require.NoError(t, err)
			require.True(t, exists)

			err = nativekubernetes.DeleteDeployment(ctx, clientset, deploymentName, namespaceName)
			require.NoError(t, err)

			exists, err = nativekubernetes.DeploymentExists(ctx, clientset, deploymentName, namespaceName)
			require.NoError(t, err)
			require.False(t, exists)
		}
	})
}

func Test_WaitForDeploymentDeleted(t *testing.T) {
	ctx := getCtx()

	// -----
	// Prepare test environment start ...
	const clusterName = kindutils.SharedClusterName

	// Ensure a local kind cluster is available for testing:
	_, err := kindutils.GetOrCreateSharedCluster(ctx)
	require.NoError(t, err)

	clientset, err := nativekubernetes.GetClientSet(ctx, "kind-"+clusterName)
	require.NoError(t, err)

	// ... prepare test environment finished.
	// -----

	t.Run("already deleted Deployment", func(t *testing.T) {
		deploymentName := "testdeployment"
		namespaceName := "test-createanddeletedeployment"

		// Ensure Deployment is absent
		err = nativekubernetes.DeleteDeployment(ctx, clientset, deploymentName, namespaceName)
		require.NoError(t, err)

		// Check there's no wait for an already deleted Deployment:
		err = nativekubernetes.WaitForDeploymentDeleted(ctx, clientset, deploymentName, namespaceName, time.Second*1)
		require.NoError(t, err)
	})
}

func Test_ListDeploymentNames(t *testing.T) {
	ctx := getCtx()

	// -----
	// Prepare test environment start ...
	const clusterName = kindutils.SharedClusterName

	// Ensure a local kind cluster is available for testing:
	_, err := kindutils.GetOrCreateSharedCluster(ctx)
	require.NoError(t, err)

	config, err := nativekubernetes.GetConfig(ctx, "kind-"+clusterName)
	require.NoError(t, err)

	clientset, err := nativekubernetes.GetClientSetFromRestConfig(ctx, config)
	require.NoError(t, err)

	namespaceName := "test-createanddeletedeployment"
	err = nativekubernetes.CreateNamespace(ctx, clientset, namespaceName)
	require.NoError(t, err)
	// ... prepare test environment finished.
	// -----

	t.Run("create and delete Deployments with list in between", func(t *testing.T) {
		deploymentNames := []string{"listdeploy-1", "listdeploy-2", "listdeploy-3"}

		// Ensure all test Deployments are absent before starting
		for _, name := range deploymentNames {
			err = nativekubernetes.DeleteDeployment(ctx, clientset, name, namespaceName)
			require.NoError(t, err)
		}

		// Create Deployments one by one and verify list grows
		for i, name := range deploymentNames {
			err = nativekubernetes.CreateDeployment(ctx, clientset, namespaceName, &kubernetesparameteroptions.KubernetesRunCommandOptions{
				DeploymentName: name,
				Image:          "ubuntu",
				Replicas:       1,
				RunCommandOptions: &parameteroptions.RunCommandOptions{
					Command: []string{"bash", "-c", "sleep 1m"},
				},
			})
			require.NoError(t, err)

			listed, err := nativekubernetes.ListDeploymentNames(ctx, clientset, namespaceName)
			require.NoError(t, err)

			for _, created := range deploymentNames[:i+1] {
				require.Contains(t, listed, created)
			}
			for _, notYetCreated := range deploymentNames[i+1:] {
				require.NotContains(t, listed, notYetCreated)
			}
		}

		// Delete Deployments one by one and verify list shrinks
		for i, name := range deploymentNames {
			err = nativekubernetes.DeleteDeployment(ctx, clientset, name, namespaceName)
			require.NoError(t, err)

			listed, err := nativekubernetes.ListDeploymentNames(ctx, clientset, namespaceName)
			require.NoError(t, err)

			for _, deleted := range deploymentNames[:i+1] {
				require.NotContains(t, listed, deleted)
			}
			for _, stillPresent := range deploymentNames[i+1:] {
				require.Contains(t, listed, stillPresent)
			}
		}
	})

	t.Run("returned deployment names are sorted", func(t *testing.T) {
		deploymentNames, err := nativekubernetes.ListDeploymentNames(ctx, clientset, namespaceName)
		require.NoError(t, err)

		require.True(t, sort.StringsAreSorted(deploymentNames))
	})
}
