// Package kube is the thin, shared Kubernetes plumbing used by the CLI-side
// features (deploy, doctor, daemon): kubeconfig loading, client construction,
// server-side apply of embedded manifests, rollout waiting and port-forward.
// It wraps client-go and controller-runtime rather than replacing them.
package kube

import (
	"fmt"

	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// FieldManager is the server-side-apply field manager used by the CLI.
const FieldManager = "goose-cli"

// RestConfig builds a *rest.Config from a kubeconfig file and optional
// context. An empty kubeconfigPath falls back to the standard loading rules
// ($KUBECONFIG, ~/.kube/config); an empty kubeContext uses the current one.
func RestConfig(kubeconfigPath, kubeContext string) (*rest.Config, error) {
	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	if kubeconfigPath != "" {
		rules.ExplicitPath = kubeconfigPath
	}
	overrides := &clientcmd.ConfigOverrides{CurrentContext: kubeContext}
	cfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, overrides).ClientConfig()
	if err != nil {
		return nil, fmt.Errorf("load kubeconfig: %w", err)
	}
	return cfg, nil
}

// NewClient builds a controller-runtime client (with a discovery-backed
// RESTMapper) for cfg using the default client-go scheme.
func NewClient(cfg *rest.Config) (client.Client, error) {
	c, err := client.New(cfg, client.Options{})
	if err != nil {
		return nil, fmt.Errorf("create kubernetes client: %w", err)
	}
	return c, nil
}
