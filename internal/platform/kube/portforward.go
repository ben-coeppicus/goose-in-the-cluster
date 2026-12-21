package kube

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/portforward"
	"k8s.io/client-go/transport/spdy"
)

// ResolvePod turns "service/<name>", "svc/<name>" or "pod/<name>" (a bare name
// is a pod) into a ready pod name; a Service resolves to a ready backing pod.
func ResolvePod(ctx context.Context, cs kubernetes.Interface, namespace, target string) (string, error) {
	kind, name, found := strings.Cut(target, "/")
	if !found {
		return target, nil
	}
	switch kind {
	case "pod", "po":
		return name, nil
	case "service", "svc":
		svc, err := cs.CoreV1().Services(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			return "", fmt.Errorf("get service %s/%s: %w", namespace, name, err)
		}
		pods, err := cs.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{
			LabelSelector: labels.SelectorFromSet(svc.Spec.Selector).String(),
		})
		if err != nil {
			return "", fmt.Errorf("list pods for service %s: %w", name, err)
		}
		for i := range pods.Items {
			if podReady(&pods.Items[i]) {
				return pods.Items[i].Name, nil
			}
		}
		return "", fmt.Errorf("service %s/%s has no ready pod", namespace, name)
	}
	return "", fmt.Errorf("unsupported port-forward target %q (use service/<name> or pod/<name>)", target)
}

func podReady(p *corev1.Pod) bool {
	if p.Status.Phase != corev1.PodRunning || p.DeletionTimestamp != nil {
		return false
	}
	for _, c := range p.Status.Conditions {
		if c.Type == corev1.PodReady {
			return c.Status == corev1.ConditionTrue
		}
	}
	return false
}

// PortForward forwards a random local port on 127.0.0.1 to remotePort of the
// pod (or a ready pod behind the service) and returns the local port plus a
// stop function. The forward also ends when ctx is cancelled.
func PortForward(ctx context.Context, cfg *rest.Config, namespace, target string, remotePort int) (int, func(), error) {
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return 0, nil, fmt.Errorf("create clientset: %w", err)
	}
	pod, err := ResolvePod(ctx, cs, namespace, target)
	if err != nil {
		return 0, nil, err
	}
	rt, upgrader, err := spdy.RoundTripperFor(cfg)
	if err != nil {
		return 0, nil, fmt.Errorf("spdy transport: %w", err)
	}
	u := cs.CoreV1().RESTClient().Post().Resource("pods").Namespace(namespace).Name(pod).SubResource("portforward").URL()
	dialer := spdy.NewDialer(upgrader, &http.Client{Transport: rt}, http.MethodPost, u)

	stopCh := make(chan struct{})
	readyCh := make(chan struct{})
	fw, err := portforward.NewOnAddresses(dialer, []string{"127.0.0.1"}, []string{fmt.Sprintf("0:%d", remotePort)},
		stopCh, readyCh, io.Discard, io.Discard)
	if err != nil {
		return 0, nil, fmt.Errorf("port-forward: %w", err)
	}
	errCh := make(chan error, 1)
	go func() { errCh <- fw.ForwardPorts() }()

	var once bool
	stop := func() {
		if !once {
			once = true
			close(stopCh)
		}
	}
	select {
	case <-readyCh:
	case err := <-errCh:
		return 0, nil, fmt.Errorf("port-forward: %w", err)
	case <-ctx.Done():
		stop()
		return 0, nil, ctx.Err()
	}
	ports, err := fw.GetPorts()
	if err != nil || len(ports) == 0 {
		stop()
		return 0, nil, fmt.Errorf("port-forward: no local port: %v", err)
	}
	go func() {
		select {
		case <-ctx.Done():
			stop()
		case err := <-errCh:
			_ = err // the forward ended on its own
		}
	}()
	return int(ports[0].Local), stop, nil
}
