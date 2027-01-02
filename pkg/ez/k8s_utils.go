package ez

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/spf13/afero"
	"github.com/torloejborg/easykube/pkg/core"
	"github.com/torloejborg/easykube/pkg/resources"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/remotecommand"

	"github.com/torloejborg/easykube/pkg/constants"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	applyv1 "k8s.io/client-go/applyconfigurations/core/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/utils/ptr"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/watch"
)

type K8SUtilsImpl struct {
	Clientset  *kubernetes.Clientset
	RestConfig *rest.Config
	Fs         afero.Fs
	ek         *core.Ek
}

func (k *K8SUtilsImpl) HasKubeConfig() bool {
	return k.Clientset != nil && k.RestConfig != nil
}

// NewK8SUtils builds the kubernetes client from ~/.kube/easykube. A missing
// kubeconfig (cluster not booted yet) is not an error - the clientset stays
// nil and HasKubeConfig reports false; a kubeconfig that exists but cannot be
// parsed is.
func NewK8SUtils(ek *core.Ek) (core.IK8SUtils, error) {

	impl := &K8SUtilsImpl{
		Clientset:  nil,
		RestConfig: nil,
		ek:         ek,
	}

	if err := impl.ReloadClientSet(); err != nil {
		return nil, err
	}

	return impl, nil
}

func (k *K8SUtilsImpl) ReloadClientSet() error {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("cannot determine homedir: %w", err)
	}

	kubeconfigPath := filepath.Join(homeDir, ".kube", "easykube")

	if !k.ek.Utils.FileOrDirExists(kubeconfigPath) {
		k.ek.Printer.FmtYellow("expecting %s to exist, boot the cluster and this message will disappear", kubeconfigPath)
		return nil
	}

	config, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return fmt.Errorf("failed to build client config from %s: %w", kubeconfigPath, err)
	}
	k.RestConfig = config

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return fmt.Errorf("failed to create kubernetes clientset: %w", err)
	}

	k.Clientset = clientset
	return nil
}

func (k *K8SUtilsImpl) GetSecret(name, namespace string) (map[string][]byte, error) {

	ctx := context.Background()
	cm, err := k.Clientset.CoreV1().Secrets(namespace).Get(ctx, name, metav1.GetOptions{
		TypeMeta: metav1.TypeMeta{},
	})

	return cm.Data, err
}

func (k *K8SUtilsImpl) PatchCoreDNS() error {

	corefile, err := resources.AppResources.ReadFile("data/coredns/coredns.config")
	if err != nil {
		return fmt.Errorf("failed to read the coredns Corefile resource: %w", err)
	}
	localdb, err := resources.AppResources.ReadFile("data/coredns/local.db")
	if err != nil {
		return fmt.Errorf("failed to read the local.db resource: %w", err)
	}

	ctx := context.Background()

	cm, err := k.Clientset.CoreV1().
		ConfigMaps("kube-system").
		Get(ctx, "coredns", metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to read the coredns configmap: %w", err)
	}

	if cm.Data == nil {
		cm.Data = map[string]string{}
	}

	cm.Data["Corefile"] = string(corefile)
	cm.Data["local.db"] = string(localdb)

	_, err = k.Clientset.CoreV1().
		ConfigMaps("kube-system").
		Update(ctx, cm, metav1.UpdateOptions{})
	if err != nil {
		return fmt.Errorf("failed to patch the coredns configmap: %w", err)
	}

	return nil
}

func (k *K8SUtilsImpl) CreateConfigmap(name, namespace string) error {
	ctx := context.Background()

	cm := corev1.ConfigMap{
		TypeMeta: metav1.TypeMeta{
			Kind:       "ConfigMap",
			APIVersion: "v1",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
		},
	}

	_, err := k.Clientset.CoreV1().ConfigMaps(namespace).Create(ctx, &cm, metav1.CreateOptions{})
	if err != nil && !apierrors.IsAlreadyExists(err) {
		return fmt.Errorf("failed to create configmap %s/%s: %w", namespace, name, err)
	}

	return nil
}

func (k *K8SUtilsImpl) UpdateConfigMap(name, namespace, key string, data []byte) error {

	ctx := context.Background()

	cm, err := k.Clientset.CoreV1().ConfigMaps(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to read configmap %s/%s: %w", namespace, name, err)
	}

	if cm.Data == nil {
		cm.Data = make(map[string]string)
	}

	cm.Data[key] = string(data)
	_, err = k.Clientset.CoreV1().ConfigMaps(namespace).Update(ctx, cm, metav1.UpdateOptions{
		FieldManager: "easykube",
	})

	if err != nil {
		return fmt.Errorf("failed to update configmap %s/%s: %w", namespace, name, err)
	}

	return nil
}

func (k *K8SUtilsImpl) GetInstalledAddons() ([]string, error) {
	result := make([]string, 0)
	addons, err := k.ReadConfigmap(constants.AddonCm, constants.DefaultNs)

	if err != nil {
		return result, err
	}

	for key := range addons {
		result = append(result, key)
	}

	return result, nil
}

func (k *K8SUtilsImpl) ReadConfigmap(name string, namespace string) (map[string]string, error) {
	result := make(map[string]string, 0)
	cmap, err := k.Clientset.CoreV1().ConfigMaps(namespace).Get(context.Background(), name,
		metav1.GetOptions{})

	if err != nil {
		return nil, fmt.Errorf("failed to read configmap %s/%s: %w", namespace, name, err)
	}

	maps.Copy(result, cmap.Data)

	return result, nil
}

func (k *K8SUtilsImpl) DeleteKeyFromConfigmap(name, namespace, key string) error {
	cmap, err := k.Clientset.CoreV1().ConfigMaps(namespace).Get(context.Background(), name,
		metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("failed to read configmap %s/%s: %w", namespace, name, err)
	}

	delete(cmap.Data, key)

	_, err = k.Clientset.CoreV1().ConfigMaps(namespace).Update(context.Background(), cmap,
		metav1.UpdateOptions{
			FieldManager: "easykube",
		})

	if err != nil {
		return fmt.Errorf("failed to delete key %s from configmap %s/%s: %w", key, namespace, name, err)
	}

	return nil
}

func (k *K8SUtilsImpl) WaitForDeploymentReadyWatch(name, namespace string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	watcher, err := k.Clientset.AppsV1().Deployments(namespace).Watch(ctx, metav1.ListOptions{
		FieldSelector:  fmt.Sprintf("metadata.name=%s", name),
		TimeoutSeconds: ptr.To(int64(60 * time.Second)),
		Watch:          true,
	})

	if err != nil {
		return fmt.Errorf("failed to set up watch: %w", err)
	}

	defer watcher.Stop()

	k.ek.Printer.FmtGreen("Waiting for deployment %q in namespace %q to become ready...", name, namespace)

	for event := range watcher.ResultChan() {
		if event.Type == watch.Error {
			return fmt.Errorf("received error event")
		}

		dep, ok := event.Object.(*appsv1.Deployment)
		if !ok {
			continue
		}

		if dep.Status.ReadyReplicas == *dep.Spec.Replicas {
			k.ek.Printer.FmtGreen("Deployment is ready!")
			return nil
		}
	}

	return fmt.Errorf("watch closed or timed out before deployment became ready")
}

func (k *K8SUtilsImpl) ListPods(namespace string) ([]string, error) {

	pods, err := k.Clientset.CoreV1().Pods(namespace).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to list pods in namespace %s: %w", namespace, err)
	}

	podList := make([]string, 0)

	for i := range pods.Items {
		podList = append(podList, pods.Items[i].Name)
	}
	return podList, nil
}

func (k *K8SUtilsImpl) ExecInPod(namespace, pod, command string, args []string) (string, string, error) {

	// Compose command
	fullCommand := append([]string{command}, args...)

	// Prepare the REST request
	req := k.Clientset.CoreV1().RESTClient().
		Post().
		Resource("pods").
		Name(pod).
		Namespace(namespace).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			//Container: containerName, // set if needed
			Command: fullCommand,
			Stdin:   false,
			Stdout:  true,
			Stderr:  true,
			TTY:     false,
		}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(k.RestConfig, "POST", req.URL())
	if err != nil {
		return "", "", fmt.Errorf("failed to create executor: %w", err)
	}

	var stdout, stderr bytes.Buffer

	err = exec.StreamWithContext(context.Background(), remotecommand.StreamOptions{
		Stdout: &stdout,
		Stderr: &stderr,
	})

	if err != nil {
		return stdout.String(), stderr.String(), fmt.Errorf("exec failed: %w", err)
	}

	return stdout.String(), stderr.String(), nil
}

func (k *K8SUtilsImpl) WaitForCRD(
	group, version, kind string,
	timeout time.Duration,
) error {
	disco, err := discovery.NewDiscoveryClientForConfig(k.RestConfig)
	if err != nil {
		return err
	}

	gvk := fmt.Sprintf("%s/%s", group, version)

	return wait.PollUntilContextTimeout(context.Background(), 1*time.Second, timeout, true, func(ctx context.Context) (bool, error) {
		apiList, err := disco.ServerResourcesForGroupVersion(gvk)
		if err != nil {
			if apierrors.IsNotFound(err) || strings.Contains(err.Error(), "not found") {
				return false, nil // group/version not registered yet, keep polling
			}
			return false, fmt.Errorf("failed to discover %s: %w", gvk, err)
		}

		for _, res := range apiList.APIResources {
			if res.Kind == kind {
				return true, nil // CRD is now available
			}
		}
		return false, nil // keep polling
	})
}

func (k *K8SUtilsImpl) CreateSecret(namespace, secretName string, data map[string]string) error {

	var isProbablyBase64 = func(s string) bool {
		decoded, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return false
		}
		// Check if re-encoding gives the original string (trims padding if any)
		reEncoded := base64.StdEncoding.EncodeToString(decoded)
		if s != reEncoded {
			return false
		}

		// Optionally: ensure it's valid UTF-8
		return utf8.Valid(decoded)
	}

	var s = applyv1.Secret(secretName, namespace)
	sdata := make(map[string][]byte)

	for k := range data {
		if isProbablyBase64(data[k]) {
			decoded, _ := base64.StdEncoding.DecodeString(data[k])
			sdata[k] = decoded
		} else {
			// If it's not base64, use as-is (convert to []byte)
			sdata[k] = []byte(data[k])
		}
	}

	s.WithData(sdata)

	_, err := k.Clientset.CoreV1().Secrets(namespace).Apply(context.Background(), s, metav1.ApplyOptions{
		FieldManager: "easykube",
	})

	return err
}

func (k *K8SUtilsImpl) CopyFileToPod(namespace, pod, container, localPath, remotePath string) error {
	file, err := k.ek.Fs.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open local file: %w", err)
	}
	defer file.Close()

	// Prepare tar archive in memory
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to stat local file: %w", err)
	}

	header, err := tar.FileInfoHeader(info, "")
	if err != nil {
		return fmt.Errorf("failed to create tar header: %w", err)
	}
	// Set header.Name to the final filename inside the container
	header.Name = filepath.ToSlash(filepath.Base(remotePath))

	if err := tw.WriteHeader(header); err != nil {
		return fmt.Errorf("failed to write tar header: %w", err)
	}
	if _, err := io.Copy(tw, file); err != nil {
		return fmt.Errorf("failed to write file to tar: %w", err)
	}
	if err := tw.Close(); err != nil {
		return fmt.Errorf("failed to close tar writer: %w", err)
	}

	// Prepare the exec command
	cmd := []string{"tar", "xmf", "-", "-C", filepath.ToSlash(filepath.Dir(remotePath))}
	req := k.Clientset.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(pod).
		Namespace(namespace).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: container,
			Command:   cmd,
			Stdin:     true,
			Stdout:    true,
			Stderr:    true,
		}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(k.RestConfig, "POST", req.URL())
	if err != nil {
		return fmt.Errorf("failed to create executor: %w", err)
	}

	err = exec.StreamWithContext(context.Background(), remotecommand.StreamOptions{
		Stdin:  &buf,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Tty:    false,
	})
	if err != nil {
		return fmt.Errorf("failed to stream tar to pod: %w", err)
	}

	return nil
}

func (k *K8SUtilsImpl) FindContainerInPod(deploymentName, namespace, containerPartialName string) (string, string, error) {
	pods, err := k.Clientset.CoreV1().Pods(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return "", "", fmt.Errorf("failed to list pods in namespace %q: %w", namespace, err)
	}

	for _, pod := range pods.Items {
		// Match pod owned by ReplicaSet linked to the Deployment
		foundOwner := false
		for _, owner := range pod.OwnerReferences {
			if owner.Kind == "ReplicaSet" && strings.HasPrefix(owner.Name, deploymentName+"-") {
				foundOwner = true
				break
			}
		}
		if !foundOwner {
			continue
		}

		// Match container by partial name
		for _, container := range pod.Spec.Containers {
			if strings.Contains(container.Name, containerPartialName) {
				return pod.Name, container.Name, nil
			}
		}
	}

	return "", "", fmt.Errorf("no pod/container found for deployment=%q, containerPartial=%q", deploymentName, containerPartialName)
}

func (k *K8SUtilsImpl) TransformExternalSecret(secret core.ExternalSecret, mockData map[string]map[string]string, addonName, namespace string) core.KubernetesSecret {

	// Initialize the Kubernetes Secret
	k8sSecret := core.KubernetesSecret{
		ApiVersion: "v1",
		Kind:       "Secret",
		Metadata: map[string]string{
			"name":      secret.Metadata.Name,
			"namespace": namespace,
		},
		Data: make(map[string]string),
		Type: "Opaque",
	}

	// Populate the Secret data from mockData
	for _, dataItem := range secret.Spec.Data {
		// Extract the key and property from remoteRef
		key := dataItem.RemoteRef.Key
		property := dataItem.RemoteRef.Property

		// Look up the value in the nested mockData structure
		if appData, exists := mockData[key]; exists {
			if value, exists := appData[property]; exists {

				k8sSecret.Data[dataItem.SecretKey] = value
			} else {
				k.ek.Printer.FmtYellow("No supplied value were matched for substitution with property '%s' in external secret '%s' mapped by '%s'",
					property,
					secret.Metadata.Name,
					key)
			}
		} else {

			k.ek.Printer.FmtYellow("Warning: Key %s not found in map sourced from addon %s for external secret",
				key,
				addonName,
				secret.Metadata.Name)
		}
	}

	return k8sSecret

}

// WaitForKindClusterReady waits for the Kind cluster to be ready by checking the node status.
func (k *K8SUtilsImpl) WaitForKindClusterReady(kubeconfig string, timeout time.Duration) error {
	// Load kubeconfig
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		return fmt.Errorf("failed to load kubeconfig: %w", err)
	}

	// Create Kubernetes clientset
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return fmt.Errorf("failed to create Kubernetes client: %w", err)
	}

	// Poll for node readiness
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	timeoutCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	for {
		select {
		case <-timeoutCtx.Done():
			return fmt.Errorf("timeout waiting for Kind cluster to be ready")
		case <-ticker.C:
			// Get nodes
			nodes, err := clientset.CoreV1().Nodes().List(context.TODO(), metav1.ListOptions{})
			if err != nil {
				continue // API server not ready yet
			}

			// Check if all nodes are ready
			allReady := true
			for _, node := range nodes.Items {
				ready := false
				for _, condition := range node.Status.Conditions {
					if condition.Type == "Ready" && condition.Status == "True" {
						ready = true
						break
					}
				}
				if !ready {
					allReady = false
					break
				}
			}

			if allReady {
				return nil // Cluster is ready
			}
		}
	}
}

func (k *K8SUtilsImpl) RestartDeployment(deploymentName, namespace string) error {

	deployment, err := k.Clientset.AppsV1().Deployments(namespace).Get(context.Background(), deploymentName, metav1.GetOptions{})
	if err != nil {
		return err
	}

	if deployment.Spec.Template.Annotations == nil {
		deployment.Spec.Template.Annotations = make(map[string]string)
	}

	deployment.Spec.Template.Annotations["kubectl.kubernetes.io/restartedAt"] = time.Now().Format(time.RFC3339)

	_, err = k.Clientset.AppsV1().Deployments(namespace).Update(context.Background(), deployment, metav1.UpdateOptions{})
	if err != nil {
		return err
	}

	return nil
}
