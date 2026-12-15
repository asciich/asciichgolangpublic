package nativekubernetes

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/archiveutils/tarutils"
	"github.com/asciich/asciichgolangpublic/pkg/archiveutils/tarutils/tarparameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandoutput"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/filesoptions"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefiles"
	"github.com/asciich/asciichgolangpublic/pkg/kubernetesutils/kuberneteserrors"
	"github.com/asciich/asciichgolangpublic/pkg/kubernetesutils/kubernetesparameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/remotecommand"
)

// extractExitCodeFromError attempts to extract an exit code from an error message
// matching the pattern "command terminated with exit code X".
// Returns the exit code and true if successful, or 0 and false otherwise.
func extractExitCodeFromError(err error) (int, bool) {
	if err == nil {
		return 0, false
	}
	re := regexp.MustCompile(`exit code (\d+)`)
	matches := re.FindStringSubmatch(err.Error())
	if len(matches) == 2 {
		code, parseErr := strconv.Atoi(matches[1])
		if parseErr == nil {
			return code, true
		}
	}
	return 0, false
}

func DeletePod(ctx context.Context, clientset *kubernetes.Clientset, podName string, namespace string) error {
	if clientset == nil {
		return tracederrors.TracedErrorNil("clientSet")
	}

	if podName == "" {
		return tracederrors.TracedErrorEmptyString("podName")
	}

	if namespace == "" {
		return tracederrors.TracedErrorEmptyString("namespace")
	}

	logging.LogInfoByCtxf(ctx, "Delete pod '%s' in namepace '%s' started.", podName, namespace)

	deletePolicy := metav1.DeletePropagationBackground
	err := clientset.CoreV1().Pods(namespace).Delete(ctx, podName, metav1.DeleteOptions{
		PropagationPolicy: &deletePolicy,
	})
	if err == nil {
		err := WaitForPodDeleted(ctx, clientset, namespace, podName, time.Second*100)
		if err != nil {
			return err
		}
		logging.LogChangedByCtxf(ctx, "Pod '%s' in namepsace '%s' deleted.", podName, namespace)
	} else {
		if apierrors.IsNotFound(err) {
			logging.LogInfoByCtxf(ctx, "Pod '%s' already absent in namespace '%s'.", podName, namespace)
		} else {
			return tracederrors.TracedErrorf("Failed to delete pod '%s' in namespace '%s': %w", podName, namespace, err)
		}
	}

	logging.LogInfoByCtxf(ctx, "Delete pod '%s' in namepace '%s' finished.", podName, namespace)

	return nil
}

func Exec(ctx context.Context, config *rest.Config, namespaceName string, options *kubernetesparameteroptions.KubernetesRunCommandOptions) (*commandoutput.CommandOutput, error) {
	if config == nil {
		return nil, tracederrors.TracedErrorNil("config")
	}

	if namespaceName == "" {
		return nil, tracederrors.TracedErrorEmptyString("namespaceName")
	}

	if options == nil {
		return nil, tracederrors.TracedErrorNil("options")
	}

	podName, err := options.GetPodName()
	if err != nil {
		return nil, err
	}

	command, err := options.GetCommand()
	if err != nil {
		return nil, err
	}

	containerName, err := options.GetContainerName()
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Exec command in container '%s' of pod '%s' in namespace '%s' started.", containerName, podName, namespaceName)

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to create clientset: %w", err)
	}

	req := clientset.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(podName).
		Namespace(namespaceName).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: containerName,
			Command:   command,
			Stdin:     options.IsStinDataAvailable(),
			Stdout:    true,
			Stderr:    true,
			TTY:       false,
		}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(config, "POST", req.URL())
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to create exec: %s", err)
	}
	var stdout, stderr bytes.Buffer

	streamOptions := remotecommand.StreamOptions{
		Stdout: &stdout,
		Stderr: &stderr,
	}
	if options.IsStinDataAvailable() {
		streamOptions.Stdin = bytes.NewReader(options.StdinBytes)
	}

	var retVal int
	err = exec.StreamWithContext(ctx, streamOptions)
	if err != nil {
		exitCode, ok := extractExitCodeFromError(err)
		if ok && options.RunCommandOptions.AllowAllExitCodes {
			retVal = exitCode
		} else {
			return nil, tracederrors.TracedErrorf("Error executing command: %s", err)
		}
	}

	stdoutBytes := stdout.Bytes()
	stderrBytes := stderr.Bytes()

	output := &commandoutput.CommandOutput{
		Stdout:     &stdoutBytes,
		Stderr:     &stderrBytes,
		ReturnCode: &retVal,
	}

	logging.LogInfoByCtxf(ctx, "Exec command in container '%s' of pod '%s' in namespace '%s' finished.", containerName, podName, namespaceName)

	return output, nil
}

func CreatePod(ctx context.Context, clientset *kubernetes.Clientset, namespaceName string, options *kubernetesparameteroptions.KubernetesRunCommandOptions) error {
	if clientset == nil {
		return tracederrors.TracedErrorNil("clientset")
	}

	if namespaceName == "" {
		return tracederrors.TracedErrorEmptyString("namespaceName")
	}

	if options == nil {
		return tracederrors.TracedErrorNil("options")
	}

	podName, err := options.GetPodName()
	if err != nil {
		return err
	}

	imageName, err := options.GetImageName()
	if err != nil {
		return err
	}

	containerName, err := options.GetContainerName()
	if err != nil {
		return err
	}

	command, err := options.GetCommand()
	if err != nil {
		return err
	}

	logging.LogInfoByCtxf(ctx, "Create pod '%s' in namespace '%s' using container image '%s' started.", podName, namespaceName, imageName)

	// Build environment variables from secrets
	envVars := []corev1.EnvVar{}
	if options.SecretEnvVars != nil {
		for envVarName, secretSource := range options.SecretEnvVars {
			envVars = append(envVars, corev1.EnvVar{
				Name: envVarName,
				ValueFrom: &corev1.EnvVarSource{
					SecretKeyRef: &corev1.SecretKeySelector{
						LocalObjectReference: corev1.LocalObjectReference{
							Name: secretSource.SecretName,
						},
						Key: secretSource.SecretKey,
					},
				},
			})
		}
	}

	// Build volumes and volume mounts from secrets
	volumes := []corev1.Volume{}
	volumeMounts := []corev1.VolumeMount{}
	if options.SecretMounts != nil {
		for mountPath, secretSource := range options.SecretMounts {
			volumeName := "secret-" + secretSource.SecretName
			volumes = append(volumes, corev1.Volume{
				Name: volumeName,
				VolumeSource: corev1.VolumeSource{
					Secret: &corev1.SecretVolumeSource{
						SecretName: secretSource.SecretName,
					},
				},
			})
			volumeMounts = append(volumeMounts, corev1.VolumeMount{
				Name:      volumeName,
				MountPath: mountPath,
				ReadOnly:  true,
			})
		}
	}

	// Build volumes and volume mounts from persistent volume claims.
	// Mounted writable since PVC content may be modified by the executed command.
	if options.PersistentVolumeClaims != nil {
		for mountPath, pvcSource := range options.PersistentVolumeClaims {
			volumeName := "pvc-" + pvcSource.PVCName
			volumes = append(volumes, corev1.Volume{
				Name: volumeName,
				VolumeSource: corev1.VolumeSource{
					PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
						ClaimName: pvcSource.PVCName,
					},
				},
			})
			volumeMounts = append(volumeMounts, corev1.VolumeMount{
				Name:      volumeName,
				MountPath: mountPath,
			})
		}
	}

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: podName,
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:         containerName,
					Image:        imageName,
					Command:      command,
					Stdin:        true,
					TTY:          true,
					Env:          envVars,
					VolumeMounts: volumeMounts,
				},
			},
			Volumes:       volumes,
			RestartPolicy: corev1.RestartPolicyNever,
		},
	}

	logging.LogInfoByCtxf(ctx, "Going to start pod '%s' in namespace '%s' using container image '%s'.", podName, namespaceName, imageName)
	_, err = clientset.CoreV1().Pods(namespaceName).Create(ctx, pod, metav1.CreateOptions{})
	if err != nil {
		if apierrors.IsAlreadyExists(err) && options.DeleteAlreadyExistingPod {
			logging.LogInfoByCtxf(ctx, "Going to delete pod already existing pod '%s' in namespace '%s' before running command.", podName, namespaceName)
			err = DeletePod(ctx, clientset, podName, namespaceName)
			if err != nil {
				return err
			}
			_, err = clientset.CoreV1().Pods(namespaceName).Create(ctx, pod, metav1.CreateOptions{})
			if err != nil {
				return tracederrors.TracedErrorf("Error creating Pod: %w", err)
			}
		} else {
			return tracederrors.TracedErrorf("Error creating Pod: %w", err)
		}
	}

	if options.WaitForPodRunning {
		err = WaitForPodRunning(ctx, clientset, namespaceName, podName, time.Minute*1)
		if err != nil {
			return err
		}
	}

	logging.LogInfoByCtxf(ctx, "Create pod '%s' in namespace '%s' using container image '%s' finished.", podName, namespaceName, imageName)

	return nil
}

func RunCommandInTemporaryPod(ctx context.Context, clientset *kubernetes.Clientset, namespaceName string, options *kubernetesparameteroptions.KubernetesRunCommandOptions) (*commandoutput.CommandOutput, error) {
	if clientset == nil {
		return nil, tracederrors.TracedErrorNil("clientset")
	}

	if namespaceName == "" {
		return nil, tracederrors.TracedErrorEmptyString("namespaceName")
	}

	if options == nil {
		return nil, tracederrors.TracedErrorNil("options")
	}

	podName, err := options.GetPodName()
	if err != nil {
		return nil, err
	}

	containerName, err := options.GetContainerName()
	if err != nil {
		return nil, err
	}

	imageName, err := options.GetImageName()
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Run command in temporary pod '%s' in namespace '%s' using container image '%s' started.", podName, namespaceName, imageName)

	err = CreatePod(ctx, clientset, namespaceName, options)
	if err != nil {
		return nil, err
	}

	// Ensure pod is deleted after executing the command
	defer func() {
		_ = DeletePod(ctx, clientset, podName, namespaceName)
	}()

	err = WaitForPodSucceeded(ctx, clientset, namespaceName, podName, time.Minute*1)

	// Always get logs, even if the pod failed
	stdout, stderr, logsErr := GetContainerLogs(ctx, clientset, namespaceName, podName, containerName)
	if logsErr != nil {
		if err != nil {
			return nil, tracederrors.TracedErrorf("pod '%s' in namespace '%s' failed and unable to retrieve logs: %w", podName, namespaceName, err)
		}
		return nil, logsErr
	}

	// Determine return code based on whether pod succeeded or failed
	retVal := 0
	if err != nil {
		// Pod failed, set return code to 1
		retVal = 1
	}

	output := &commandoutput.CommandOutput{
		ReturnCode: &retVal,
		Stdout:     &stdout,
		Stderr:     &stderr,
	}

	// Return output with error if pod failed
	if err != nil {
		return output, err
	}

	logging.LogInfoByCtxf(ctx, "Run command in temporary pod '%s' in namespace '%s' using container image '%s' finished.", podName, namespaceName, imageName)

	return output, nil
}

// RunCommand executes a command in an existing pod and returns the output.
// Unlike RunCommandInTemporaryPod, this function does not create a new pod but executes
// the command in an already running pod using kubectl exec semantics.
func RunCommand(ctx context.Context, config *rest.Config, namespaceName string, options *kubernetesparameteroptions.KubernetesRunCommandOptions) (*commandoutput.CommandOutput, error) {
	if config == nil {
		return nil, tracederrors.TracedErrorNil("config")
	}

	if namespaceName == "" {
		return nil, tracederrors.TracedErrorEmptyString("namespaceName")
	}

	if options == nil {
		return nil, tracederrors.TracedErrorNil("options")
	}

	podName, err := options.GetPodName()
	if err != nil {
		return nil, err
	}

	containerName, err := options.GetContainerName()
	if err != nil {
		return nil, err
	}

	command, err := options.GetCommand()
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Run command in pod '%s' container '%s' in namespace '%s' started.", podName, containerName, namespaceName)

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to create clientset: %w", err)
	}

	req := clientset.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(podName).
		Namespace(namespaceName).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: containerName,
			Command:   command,
			Stdin:     options.IsStinDataAvailable(),
			Stdout:    true,
			Stderr:    true,
			TTY:       false,
		}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(config, "POST", req.URL())
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to create exec: %s", err)
	}

	var stdout, stderr bytes.Buffer

	streamOptions := remotecommand.StreamOptions{
		Stdout: &stdout,
		Stderr: &stderr,
	}
	if options.IsStinDataAvailable() {
		streamOptions.Stdin = bytes.NewReader(options.StdinBytes)
	}

	var retVal int
	err = exec.StreamWithContext(ctx, streamOptions)
	if err != nil {
		exitCode, ok := extractExitCodeFromError(err)
		if ok && options.RunCommandOptions.AllowAllExitCodes {
			retVal = exitCode
		} else {
			return nil, tracederrors.TracedErrorf("Error executing command: %s", err)
		}
	}

	stdoutBytes := stdout.Bytes()
	stderrBytes := stderr.Bytes()

	output := &commandoutput.CommandOutput{
		Stdout:     &stdoutBytes,
		Stderr:     &stderrBytes,
		ReturnCode: &retVal,
	}

	logging.LogInfoByCtxf(ctx, "Run command in pod '%s' container '%s' in namespace '%s' finished.", podName, containerName, namespaceName)

	return output, nil
}

func PodExists(ctx context.Context, clientSet *kubernetes.Clientset, podName string, namespace string) (bool, error) {
	if clientSet == nil {
		return false, tracederrors.TracedErrorNil("clientSet")
	}

	if podName == "" {
		return false, tracederrors.TracedErrorEmptyString("podName")
	}

	if namespace == "" {
		return false, tracederrors.TracedErrorEmptyString("namespace")
	}

	_, err := clientSet.CoreV1().Pods(namespace).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		if !apierrors.IsNotFound(err) {
			return false, tracederrors.TracedErrorf("Failed to get pod '%s' in namespace '%s' to check if exists: %w", podName, namespace, err)
		}
	}

	exists := err == nil

	if exists {
		logging.LogInfoByCtxf(ctx, "Pod '%s' in namespace '%s' exists.", podName, namespace)
	} else {
		logging.LogInfoByCtxf(ctx, "Pod '%s' in namespace '%s' does not exist.", podName, namespace)
	}

	return exists, nil
}

func WaitForPodDeleted(ctx context.Context, clientset *kubernetes.Clientset, namespaceName string, podName string, timeout time.Duration) error {
	if clientset == nil {
		return tracederrors.TracedErrorNil("clientSet")
	}

	if podName == "" {
		return tracederrors.TracedErrorEmptyString("podName")
	}

	if namespaceName == "" {
		return tracederrors.TracedErrorEmptyString("namespace")
	}

	logging.LogInfoByCtxf(ctx, "Wait for pod '%s' in namespace '%s' to be deleted started.", podName, namespaceName)

	pod, err := clientset.CoreV1().Pods(namespaceName).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			logging.LogInfoByCtxf(ctx, "Pod '%s' in namespace '%s' is already deleted.", podName, namespaceName)
			return nil
		}

		return tracederrors.TracedErrorf("failed to get pod '%s' in namespace '%s' to wait for its deletion: %w", podName, namespaceName, err)
	}

	// Start the watch exactly at the state we just read. Without the resource
	// version a deletion between the Get above and the Watch below would not
	// produce an event and the function would wait until the timeout.
	w, err := clientset.CoreV1().Pods(namespaceName).Watch(ctx, metav1.ListOptions{
		FieldSelector:   fmt.Sprintf("metadata.name=%s", podName),
		ResourceVersion: pod.ResourceVersion,
	})
	if err != nil {
		if apierrors.IsNotFound(err) {
			logging.LogInfoByCtxf(ctx, "Pod '%s' in namespace '%s' is already deleted.", podName, namespaceName)
			return nil
		}

		return tracederrors.TracedErrorf("failed to set up watch for pod '%s' in namespace '%s': %w", podName, namespaceName, err)
	}
	defer w.Stop()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		select {
		case _, ok := <-w.ResultChan():
			if !ok {
				return tracederrors.TracedErrorf("watch channel closed unexpectedly when waiting for pod '%s' in namespace '%s' to be deleted", podName, namespaceName)
			}

			_, err := clientset.CoreV1().Pods(namespaceName).Get(ctx, podName, metav1.GetOptions{})
			if apierrors.IsNotFound(err) {
				logging.LogInfoByCtxf(ctx, "Pod '%s' in namespace '%s' is now deleted.", podName, namespaceName)
				return nil
			}

			logging.LogInfoByCtxf(ctx, "Still waiting for pod '%s' in namespace '%s' to be deleted.", podName, namespaceName)
		case <-timer.C:
			return tracederrors.TracedErrorf("timeout waiting for pod '%s' in namespace '%s' to be deleted", podName, namespaceName)
		case <-ctx.Done():
			return ctx.Err() // Context was cancelled
		}
	}
}

func WaitForPodRunning(ctx context.Context, clientSet *kubernetes.Clientset, namespace string, podName string, timeout time.Duration) error {
	if clientSet == nil {
		return tracederrors.TracedErrorNil("clientSet")
	}

	if podName == "" {
		return tracederrors.TracedErrorEmptyString("podName")
	}

	if namespace == "" {
		return tracederrors.TracedErrorEmptyString("namespace")
	}

	logging.LogInfoByCtxf(ctx, "Wait for pod '%s' in namespace '%s' to be running started.", podName, namespace)

	w, err := clientSet.CoreV1().Pods(namespace).Watch(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("metadata.name=%s", podName),
	})
	if err != nil {
		return fmt.Errorf("failed to set up watch for pod %s: %w", podName, err)
	}
	defer w.Stop()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		select {
		case event, ok := <-w.ResultChan():
			if !ok {
				return tracederrors.TracedErrorf("watch channel closed unexpectedly when waiting for pod '%s' in namespace '%s' to be running", podName, namespace)
			}

			pod, ok := event.Object.(*corev1.Pod)
			if !ok {
				continue
			}

			if pod.Status.Phase == corev1.PodRunning {
				logging.LogInfoByCtxf(ctx, "Wait for pod '%s' in namespace '%s' to be running finished. Pod is now running", podName, namespace)
				return nil
			}
			// If pod is in a failed state, exit early
			if pod.Status.Phase == corev1.PodFailed || pod.Status.Phase == corev1.PodSucceeded {
				return tracederrors.TracedErrorf("pod '%s' in namespace '%s' entered phase %s before running", podName, namespace, pod.Status.Phase)
			}
		case <-timer.C:
			return tracederrors.TracedErrorf("timeout waiting for pod '%s' in namespace '%s' to be running", podName, namespace)
		case <-ctx.Done():
			return ctx.Err() // Context was cancelled
		}
	}

}

func WaitForPodSucceeded(ctx context.Context, clientSet *kubernetes.Clientset, namespace string, podName string, timeout time.Duration) error {
	if clientSet == nil {
		return tracederrors.TracedErrorNil("clientSet")
	}

	if podName == "" {
		return tracederrors.TracedErrorEmptyString("podName")
	}

	if namespace == "" {
		return tracederrors.TracedErrorEmptyString("namespace")
	}

	logging.LogInfoByCtxf(ctx, "Wait for pod '%s' in namespace '%s' to be succeeded started.", podName, namespace)

	w, err := clientSet.CoreV1().Pods(namespace).Watch(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("metadata.name=%s", podName),
	})
	if err != nil {
		return fmt.Errorf("failed to set up watch for pod %s: %w", podName, err)
	}
	defer w.Stop()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		select {
		case event, ok := <-w.ResultChan():
			if !ok {
				return tracederrors.TracedErrorf("watch channel closed unexpectedly when waiting for pod '%s' in namespace '%s' to be succeeded", podName, namespace)
			}

			pod, ok := event.Object.(*corev1.Pod)
			if !ok {
				continue
			}

			if pod.Status.Phase == corev1.PodSucceeded {
				logging.LogInfoByCtxf(ctx, "Wait for pod '%s' in namespace '%s' to be succeeded finished. Pod is now succeeded.", podName, namespace)
				return nil
			}
			// If pod is in a failed state, exit early
			if pod.Status.Phase == corev1.PodFailed {
				return tracederrors.TracedErrorf("%w: pod '%s' in namespace '%s' failed", kuberneteserrors.ErrPodInFailedState, podName, namespace)
			}
		case <-timer.C:
			return tracederrors.TracedErrorf("timeout waiting for pod '%s' in namespace '%s' to be succeeded", podName, namespace)
		case <-ctx.Done():
			return ctx.Err() // Context was cancelled
		}
	}
}

func CopyFileToPod(ctx context.Context, config *rest.Config, localFile string, destPath string, podName string, containerName string, namespaceName string) error {
	if config == nil {
		return tracederrors.TracedErrorNil("config")
	}

	if localFile == "" {
		return tracederrors.TracedErrorEmptyString("localFile")
	}

	if destPath == "" {
		return tracederrors.TracedErrorEmptyString("destPath")
	}

	if podName == "" {
		return tracederrors.TracedErrorEmptyString("podName")
	}

	if namespaceName == "" {
		return tracederrors.TracedErrorEmptyString("namespaceName")
	}

	logging.LogInfoByCtxf(ctx, "Copy local file '%s' as '%s' into container '%s' of pod '%s' of namespace '%s' started.", localFile, destPath, containerName, podName, namespaceName)

	tarReader, err := tarutils.FileToTarReader(localFile, &tarparameteroptions.FileToTarOptions{
		OverrideFileName: filepath.Base(destPath),
	})
	if err != nil {
		return err
	}

	clientset, err := GetClientSetFromRestConfig(ctx, config)
	if err != nil {
		return err
	}

	// Verify that the pod exists
	_, err = clientset.CoreV1().Pods(namespaceName).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return tracederrors.TracedErrorf("pod '%s' not found in namespace '%s'", podName, namespaceName)
		}
		return tracederrors.TracedErrorf("failed to get pod '%s' in namespace '%s': %w", podName, namespaceName, err)
	}

	req := clientset.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(podName).
		Namespace(namespaceName).
		SubResource("exec").
		Param("container", containerName).
		VersionedParams(&corev1.PodExecOptions{
			Command: []string{"tar", "xf", "-", "-C", filepath.Dir(destPath)},
			Stdin:   true,
			Stdout:  true,
			Stderr:  true,
			TTY:     false,
		}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(config, "POST", req.URL())
	if err != nil {
		return fmt.Errorf("failed to create executor: %w", err)
	}

	var stdout, stderr bytes.Buffer
	err = exec.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdin:  tarReader,
		Stdout: &stdout,
		Stderr: &stderr,
		Tty:    false,
	})
	if err != nil {
		return tracederrors.TracedErrorf("failed to copy file to pod: %w", err)
	}

	logging.LogInfoByCtxf(ctx, "Copy local file '%s' as '%s' into container '%s' of pod '%s' of namespace '%s' finished.", localFile, destPath, containerName, podName, namespaceName)

	return nil
}

// CopyFileFromPod copies a file from a container in a pod to the local filesystem
// Similar to: kubectl cp <namespace>/<pod>:<container> <local-path>
func CopyFileFromPod(ctx context.Context, config *rest.Config, podName string, namespaceName string, containerName string, srcPath string, destFile string) error {
	if config == nil {
		return tracederrors.TracedErrorNil("config")
	}
	if podName == "" {
		return tracederrors.TracedErrorEmptyString("podName")
	}
	if namespaceName == "" {
		return tracederrors.TracedErrorEmptyString("namespaceName")
	}
	if containerName == "" {
		return tracederrors.TracedErrorEmptyString("containerName")
	}
	if srcPath == "" {
		return tracederrors.TracedErrorEmptyString("srcPath")
	}
	if destFile == "" {
		return tracederrors.TracedErrorEmptyString("destFile")
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return tracederrors.TracedErrorf("failed to create kubernetes client: %w", err)
	}

	// Validate pod exists before attempting copy
	_, err = clientset.CoreV1().Pods(namespaceName).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		return tracederrors.TracedErrorf("pod '%s' not found in namespace '%s': %w", podName, namespaceName, err)
	}

	logging.LogInfoByCtxf(ctx, "Copy file '%s' from container '%s' of pod '%s' of namespace '%s' to local '%s' started.", srcPath, containerName, podName, namespaceName, destFile)

	destDir := filepath.Dir(destFile)
	if err := nativefiles.CreateDirectory(ctx, destDir, &filesoptions.CreateOptions{}); err != nil {
		return tracederrors.TracedErrorf("failed to create destination directory '%s': %w", destDir, err)
	}

	// Create destination file
	destFileHandle, err := nativefiles.OpenAsWriteCloser(ctx, destFile, &filesoptions.WriteOptions{})
	if err != nil {
		return tracederrors.TracedErrorf("failed to create destination file '%s': %w", destFile, err)
	}
	defer destFileHandle.Close()

	// Use kubectl exec to cat the file and stream it back
	req := clientset.CoreV1().RESTClient().
		Post().
		Resource("pods").
		Name(podName).
		Namespace(namespaceName).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: containerName,
			Command:   []string{"cat", srcPath},
			Stdin:     false,
			Stdout:    true,
			Stderr:    true,
			TTY:       false,
		}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(config, "POST", req.URL())
	if err != nil {
		return tracederrors.TracedErrorf("failed to create executor: %w", err)
	}

	var stderr bytes.Buffer
	err = exec.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdin:  nil,
		Stdout: destFileHandle,
		Stderr: &stderr,
		Tty:    false,
	})
	if err != nil {
		return tracederrors.TracedErrorf("failed to copy file from pod: %w", err)
	}

	logging.LogInfoByCtxf(ctx, "Copy file '%s' from container '%s' of pod '%s' of namespace '%s' to local '%s' finished.", srcPath, containerName, podName, namespaceName, destFile)

	return nil
}

func ListPods(ctx context.Context, clientset *kubernetes.Clientset, namespaceName string) ([]string, error) {
	if clientset == nil {
		return nil, tracederrors.TracedErrorNil("clientset")
	}

	if namespaceName == "" {
		return nil, tracederrors.TracedErrorEmptyString("namespaceName")
	}

	podList, err := clientset.CoreV1().Pods(namespaceName).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to list pods in namespace '%s'.", namespaceName)
	}

	podNames := []string{}
	for _, pod := range podList.Items {
		podNames = append(podNames, pod.Name)
	}

	logging.LogInfoByCtxf(ctx, "Found '%d' pods in namespace '%s'.", len(podNames), namespaceName)

	sort.Strings(podNames)

	return podNames, nil
}

func ListPodNames(ctx context.Context, clientset *kubernetes.Clientset, namespaceName string) ([]string, error) {
	return ListPods(ctx, clientset, namespaceName)
}

// ValidateSSHKeyInSecret tests if a Kubernetes secret contains a valid SSH private key
// by creating a temporary pod with the key mounted and attempting to SSH into a target host.
// The function:
// 1. Creates a temporary pod with the SSH private key mounted from the secret
// 2. Copies the key to a writable location (secret volumes are read-only)
// 3. Attempts SSH connection to the target host
// 4. Returns true if authentication succeeds, false otherwise
// 5. Cleans up the temporary pod
func ValidateSSHKeyInSecret(
	ctx context.Context,
	clientset *kubernetes.Clientset,
	options *kubernetesparameteroptions.ValidateSshKeyInSecretOptions,
) (bool, error) {
	if clientset == nil {
		return false, tracederrors.TracedErrorNil("clientset")
	}

	if options == nil {
		return false, tracederrors.TracedErrorNil("options")
	}

	if err := options.Validate(); err != nil {
		return false, err
	}

	logging.LogInfoByCtxf(ctx, "Validate SSH key in secret '%s' in namespace '%s' started.", options.SecretName, options.Namespace)

	podName := "ssh-test-" + options.SecretName
	mountPath := "/etc/ssh-key"
	keyFilePath := mountPath + "/" + options.SecretKey

	// Build SSH command with strict options for non-interactive testing
	sshArgs := "-o BatchMode=yes"
	if options.SkipHostKeyValidation {
		sshArgs += " -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null"
	}

	timeoutSeconds, err := options.GetConnectionTimeoutSeconds()
	if err != nil {
		return false, err
	}

	sshArgs += fmt.Sprintf(" -o ConnectTimeout=%s -o ConnectionAttempts=%d", timeoutSeconds, options.ConnectionAttempts)

	// Use kroniak/ssh-client (Alpine-based with openssh-client pre-installed)
	// Copy key from read-only secret mount to /tmp for chmod
	sshCommand := []string{
		"sh", "-c",
		fmt.Sprintf(
			"cp %s /tmp/ssh_key && "+
				"chmod 600 /tmp/ssh_key && "+
				"ssh -i /tmp/ssh_key -p %d %s %s@%s 'echo SSH_SUCCESS'",
			keyFilePath,
			options.TargetPort,
			sshArgs,
			options.TargetUser,
			options.TargetHost,
		),
	}

	output, err := RunCommandInTemporaryPod(
		ctx,
		clientset,
		options.Namespace,
		&kubernetesparameteroptions.KubernetesRunCommandOptions{
			Image:                    "kroniak/ssh-client:latest",
			PodName:                  podName,
			DeleteAlreadyExistingPod: true,
			SecretMounts: map[string]kubernetesparameteroptions.SecretMountSource{
				mountPath: {
					SecretName: options.SecretName,
				},
			},
			RunCommandOptions: &parameteroptions.RunCommandOptions{
				Command:           sshCommand,
				TimeoutString:     "60 seconds",
				AllowAllExitCodes: true,
			},
		},
	)

	// Handle pod failure - RunCommandInTemporaryPod now returns output with error
	if err != nil {
		// Check if it's a pod failure error - if so, we should have output
		if strings.Contains(err.Error(), "pod '"+podName+"' in namespace '"+options.Namespace+"' failed") {
			logging.LogInfoByCtxf(ctx, "SSH test pod failed, checking output...")
			// Output should be available from RunCommandInTemporaryPod
			if output == nil {
				return false, tracederrors.TracedErrorf("SSH test pod failed and no output available: %w", err)
			}
		} else {
			return false, tracederrors.TracedErrorf("failed to run SSH test pod: %w", err)
		}
	}

	returnCode, err := output.GetReturnCode()
	if err != nil {
		return false, tracederrors.TracedErrorf("failed to get return code: %w", err)
	}

	stdout, err := output.GetStdoutAsString()
	if err != nil {
		return false, tracederrors.TracedErrorf("failed to get stdout: %w", err)
	}

	stderr, err := output.GetStderrAsString()
	if err != nil {
		return false, tracederrors.TracedErrorf("failed to get stderr: %w", err)
	}

	// Check if SSH connection succeeded
	// Success is indicated by:
	// 1. Return code 0
	// 2. Output contains "SSH_SUCCESS"
	if returnCode == 0 && strings.Contains(stdout, "SSH_SUCCESS") {
		logging.LogInfoByCtxf(ctx, "SSH key validation successful for host %s@%s:%d", options.TargetUser, options.TargetHost, options.TargetPort)
		logging.LogInfoByCtxf(ctx, "Validate SSH key in secret '%s' in namespace '%s' finished successfully.", options.SecretName, options.Namespace)
		return true, nil
	}

	// Log failure details
	logging.LogInfoByCtxf(
		ctx,
		"SSH key validation failed for host %s@%s:%d (exit code: %d, stdout: %s, stderr: %s)",
		options.TargetUser,
		options.TargetHost,
		options.TargetPort,
		returnCode,
		strings.TrimSpace(stdout),
		strings.TrimSpace(stderr),
	)

	logging.LogInfoByCtxf(ctx, "Validate SSH key in secret '%s' in namespace '%s' finished with failure.", options.SecretName, options.Namespace)

	return false, nil
}
