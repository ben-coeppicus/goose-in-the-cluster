package kube

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"sort"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/yaml"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Action describes what applying an object does (or would do).
type Action string

// Apply outcomes.
const (
	ActionCreate    Action = "create"
	ActionConfigure Action = "configure"
	ActionUnchanged Action = "unchanged"
	ActionDelete    Action = "delete"
)

// Object identifies one manifest object and the effect of applying it.
type Object struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Namespace  string `json:"namespace,omitempty"`
	Name       string `json:"name"`
	Action     Action `json:"action"`
}

// ApplyOptions tunes ApplyYAML.
type ApplyOptions struct {
	// DryRun asks the API server to validate and compute the result without
	// persisting anything (server-side dry-run).
	DryRun bool
}

// kindOrder is the dependency order: namespaces and CRDs first, workloads last.
var kindOrder = map[string]int{
	"Namespace": 0, "CustomResourceDefinition": 1, "ServiceAccount": 2,
	"Secret": 3, "ConfigMap": 3, "ClusterRole": 4, "Role": 4,
	"ClusterRoleBinding": 5, "RoleBinding": 5, "PersistentVolumeClaim": 6,
	"Service": 7,
}

func rank(kind string) int {
	if r, ok := kindOrder[kind]; ok {
		return r
	}
	return 100
}

// ParseYAML decodes a multi-document manifest into unstructured objects,
// skipping empty documents, in dependency order (namespace first).
func ParseYAML(manifest []byte) ([]*unstructured.Unstructured, error) {
	dec := yaml.NewYAMLOrJSONDecoder(bytes.NewReader(manifest), 4096)
	var objs []*unstructured.Unstructured
	for {
		obj := &unstructured.Unstructured{}
		if err := dec.Decode(&obj.Object); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, fmt.Errorf("decode manifest: %w", err)
		}
		if len(obj.Object) == 0 {
			continue
		}
		if obj.GetKind() == "" || obj.GetName() == "" {
			return nil, fmt.Errorf("manifest object missing kind or name: %v", obj.Object)
		}
		objs = append(objs, obj)
	}
	sort.SliceStable(objs, func(i, j int) bool { return rank(objs[i].GetKind()) < rank(objs[j].GetKind()) })
	return objs, nil
}

func describe(o *unstructured.Unstructured, a Action) Object {
	return Object{APIVersion: o.GetAPIVersion(), Kind: o.GetKind(), Namespace: o.GetNamespace(), Name: o.GetName(), Action: a}
}

// ApplyYAML server-side-applies every object of a multi-document manifest
// (field manager "goose-cli"), namespace first, and reports what happened to
// each. With DryRun nothing is persisted and the result is the exact list of
// objects that would be created or changed.
func ApplyYAML(ctx context.Context, c client.Client, manifest []byte, opts ApplyOptions) ([]Object, error) {
	objs, err := ParseYAML(manifest)
	if err != nil {
		return nil, err
	}
	out := make([]Object, 0, len(objs))
	// A dry run cannot validate namespaced objects whose namespace is itself
	// only about to be created; those are reported as creates unvalidated.
	pendingNS := map[string]bool{}
	for _, obj := range objs {
		if opts.DryRun && obj.GetNamespace() != "" && pendingNS[obj.GetNamespace()] {
			out = append(out, describe(obj, ActionCreate))
			continue
		}
		action, err := applyOne(ctx, c, obj, opts.DryRun)
		if err != nil {
			return out, fmt.Errorf("apply %s %s: %w", obj.GetKind(), obj.GetName(), err)
		}
		if opts.DryRun && obj.GetKind() == "Namespace" && action == ActionCreate {
			pendingNS[obj.GetName()] = true
		}
		out = append(out, describe(obj, action))
	}
	return out, nil
}

func applyOne(ctx context.Context, c client.Client, obj *unstructured.Unstructured, dryRun bool) (Action, error) {
	existing := &unstructured.Unstructured{}
	existing.SetGroupVersionKind(obj.GroupVersionKind())
	getErr := c.Get(ctx, client.ObjectKeyFromObject(obj), existing)
	if getErr != nil && !apierrors.IsNotFound(getErr) {
		return "", getErr
	}
	patchOpts := []client.PatchOption{client.FieldOwner(FieldManager), client.ForceOwnership}
	if dryRun {
		patchOpts = append(patchOpts, client.DryRunAll)
	}
	result := obj.DeepCopy()
	if err := c.Patch(ctx, result, client.Apply, patchOpts...); err != nil { //nolint:staticcheck // server-side apply of unstructured objects
		return "", err
	}
	switch {
	case apierrors.IsNotFound(getErr):
		return ActionCreate, nil
	case existing.GetResourceVersion() == result.GetResourceVersion():
		return ActionUnchanged, nil
	default:
		return ActionConfigure, nil
	}
}

// DeleteYAML deletes every object of a manifest, in reverse dependency order
// (workloads first, namespace last). Missing objects are ignored.
func DeleteYAML(ctx context.Context, c client.Client, manifest []byte) ([]Object, error) {
	objs, err := ParseYAML(manifest)
	if err != nil {
		return nil, err
	}
	out := make([]Object, 0, len(objs))
	for i := len(objs) - 1; i >= 0; i-- {
		obj := objs[i]
		if err := c.Delete(ctx, obj); err != nil && !apierrors.IsNotFound(err) {
			return out, fmt.Errorf("delete %s %s: %w", obj.GetKind(), obj.GetName(), err)
		}
		out = append(out, describe(obj, ActionDelete))
	}
	return out, nil
}
