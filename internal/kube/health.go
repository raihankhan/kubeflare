package kube

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// HealthReport summarizes the cluster reachability and broad health.
type HealthReport struct {
	Reachable       bool
	ServerVersion   string
	NodeCount       int
	ReadyNodes      int
	NamespaceCount  int
	Warnings        []string
}

// CheckHealth runs a few cheap probes to populate a HealthReport. Each
// probe is independent and best-effort; we collect warnings rather than
// fail on the first error so the user sees the full picture.
func CheckHealth(ctx context.Context, client kubernetes.Interface) HealthReport {
	hr := HealthReport{}
	if client == nil {
		hr.Warnings = append(hr.Warnings, "no client")
		return hr
	}

	// 1. Server version — proves the API server is reachable. This is
	// out-of-band of the timeout context so a partial first probe doesn't
	// poison subsequent ones.
	info, err := client.Discovery().ServerVersion()
	if err != nil {
		hr.Warnings = append(hr.Warnings, "discovery: "+err.Error())
		return hr
	}
	hr.Reachable = true
	hr.ServerVersion = info.GitVersion

	// 2 & 3: a fresh timeout context for the remaining probes so a
	// timeout on the nodes call doesn't cancel the namespaces call too.
	bg, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// 2. Nodes — basic health: how many we have and how many are Ready.
	if nodes, err := client.CoreV1().Nodes().List(bg, metav1.ListOptions{}); err == nil && nodes != nil {
		hr.NodeCount = len(nodes.Items)
		for _, n := range nodes.Items {
			for _, cond := range n.Status.Conditions {
				if cond.Type == corev1.NodeReady && cond.Status == corev1.ConditionTrue {
					hr.ReadyNodes++
					break
				}
			}
		}
		if hr.NodeCount > 0 && hr.ReadyNodes < hr.NodeCount {
			hr.Warnings = append(hr.Warnings,
				fmt.Sprintf("%d of %d nodes are NotReady", hr.NodeCount-hr.ReadyNodes, hr.NodeCount))
		}
	} else if err != nil {
		hr.Warnings = append(hr.Warnings, "list nodes: "+err.Error())
	}

	// 3. Namespaces — quick sanity check.
	if nss, err := client.CoreV1().Namespaces().List(bg, metav1.ListOptions{}); err == nil && nss != nil {
		hr.NamespaceCount = len(nss.Items)
	} else if err != nil {
		hr.Warnings = append(hr.Warnings, "list namespaces: "+err.Error())
	}

	return hr
}
