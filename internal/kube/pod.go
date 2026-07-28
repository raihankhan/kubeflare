package kube

import (
	"bytes"
	"context"
	"fmt"
	"io"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// ListPods returns all pods in the given namespace.
func ListPods(ctx context.Context, client kubernetes.Interface, namespace string) ([]corev1.Pod, error) {
	if client == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}
	list, err := client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing pods: %w", err)
	}
	return list.Items, nil
}

// GetPod returns a single pod by name in the given namespace.
func GetPod(ctx context.Context, client kubernetes.Interface, namespace, name string) (*corev1.Pod, error) {
	if client == nil {
		return nil, fmt.Errorf("kubernetes client is nil")
	}
	pod, err := client.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("getting pod %q: %w", name, err)
	}
	return pod, nil
}

// DeletePod removes a pod from the given namespace.
func DeletePod(ctx context.Context, client kubernetes.Interface, namespace, name string) error {
	if client == nil {
		return fmt.Errorf("kubernetes client is nil")
	}
	if err := client.CoreV1().Pods(namespace).Delete(ctx, name, metav1.DeleteOptions{}); err != nil {
		return fmt.Errorf("deleting pod %q: %w", name, err)
	}
	return nil
}

// StreamPodLogs opens a log stream for the given pod and writes each line
// to the returned channel. The channel is closed when the stream ends or
// ctx is cancelled.
func StreamPodLogs(ctx context.Context, client kubernetes.Interface, namespace, podName string, follow bool, tailLines int64) (<-chan string, <-chan error, error) {
	if client == nil {
		return nil, nil, fmt.Errorf("kubernetes client is nil")
	}
	opts := &corev1.PodLogOptions{
		Follow:     follow,
		TailLines:  &tailLines,
		Timestamps: false,
	}
	req := client.CoreV1().Pods(namespace).GetLogs(podName, opts)
	stream, err := req.Stream(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("opening log stream: %w", err)
	}
	lineCh := make(chan string, 64)
	errCh := make(chan error, 1)
	go func() {
		defer close(lineCh)
		defer close(errCh)
		defer stream.Close()
		buf := make([]byte, 4096)
		var line bytes.Buffer
		for {
			n, err := stream.Read(buf)
			if n > 0 {
				line.Write(buf[:n])
				for {
					idx := bytes.IndexByte(line.Bytes(), '\n')
					if idx < 0 {
						break
					}
					lineCh <- line.String()[:idx]
					line.Next(idx + 1)
				}
			}
			if err != nil {
				if err == io.EOF {
					if line.Len() > 0 {
						lineCh <- line.String()
					}
					return
				}
				errCh <- err
				return
			}
		}
	}()
	return lineCh, errCh, nil
}
