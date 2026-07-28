package kube

import (
	"path/filepath"
	"testing"

	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

func writeTestKubeconfig(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	cfg := api.Config{
		CurrentContext: "ctx-a",
		Clusters: map[string]*api.Cluster{
			"cluster-a": {Server: "https://example.test"},
			"cluster-b": {Server: "https://other.test"},
		},
		AuthInfos: map[string]*api.AuthInfo{
			"user-a": {Token: "test-token"},
			"user-b": {Token: "other-token"},
		},
		Contexts: map[string]*api.Context{
			"ctx-a": {Cluster: "cluster-a", AuthInfo: "user-a", Namespace: "prod"},
			"ctx-b": {Cluster: "cluster-b", AuthInfo: "user-b"},
		},
	}
	if err := clientcmd.WriteToFile(cfg, path); err != nil {
		t.Fatalf("write kubeconfig: %v", err)
	}
	return path
}

func TestListContexts(t *testing.T) {
	path := writeTestKubeconfig(t)
	got, err := ListContexts(path)
	if err != nil {
		t.Fatalf("ListContexts: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].Name != "ctx-a" || !got[0].IsActive {
		t.Errorf("first context = %#v, want active ctx-a", got[0])
	}
	if got[0].Namespace != "prod" {
		t.Errorf("ctx-a namespace = %q, want prod", got[0].Namespace)
	}
	if got[1].Namespace != "default" {
		t.Errorf("ctx-b namespace = %q, want default", got[1].Namespace)
	}
}

func TestSetCurrentContext(t *testing.T) {
	path := writeTestKubeconfig(t)
	if err := SetCurrentContext(path, "ctx-b"); err != nil {
		t.Fatalf("SetCurrentContext: %v", err)
	}
	got, err := CurrentContext(path)
	if err != nil {
		t.Fatalf("CurrentContext: %v", err)
	}
	if got != "ctx-b" {
		t.Errorf("current = %q, want ctx-b", got)
	}
}

func TestSetCurrentContextMissing(t *testing.T) {
	path := writeTestKubeconfig(t)
	if err := SetCurrentContext(path, "missing"); err == nil {
		t.Fatal("expected error for missing context")
	}
}

func TestSetContextNamespace(t *testing.T) {
	path := writeTestKubeconfig(t)
	if err := SetContextNamespace(path, "ctx-a", "staging"); err != nil {
		t.Fatalf("SetContextNamespace: %v", err)
	}
	cfg, err := clientcmd.LoadFromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Contexts["ctx-a"].Namespace; got != "staging" {
		t.Errorf("namespace = %q, want staging", got)
	}
}

func TestAddNewContext(t *testing.T) {
	path := writeTestKubeconfig(t)
	if err := AddNewContext(path, "ctx-c", "cluster-c", "https://c.test", "user-c", "token-c"); err != nil {
		t.Fatalf("AddNewContext: %v", err)
	}
	cfg, err := clientcmd.LoadFromFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Contexts["ctx-c"].Cluster != "cluster-c" {
		t.Errorf("ctx-c not written correctly: %#v", cfg.Contexts["ctx-c"])
	}
	if cfg.AuthInfos["user-c"].Token != "token-c" {
		t.Error("auth token not written")
	}
}

func TestAddNewContextRejectsBadNames(t *testing.T) {
	path := writeTestKubeconfig(t)
	cases := []struct {
		name      string
		ctx, cluster, user, url string
	}{
		{"empty context", "", "cluster", "user", "https://x.test"},
		{"path traversal cluster", "ctx", "../../etc/passwd", "user", "https://x.test"},
		{"newline injection", "ctx", "cluster\nfoo", "user", "https://x.test"},
		{"yaml-significant bracket", "ctx", "cluster", "user}", "https://x.test"},
		{"control char", "ctx", "cluster", "user\x00name", "https://x.test"},
		{"bad url scheme", "ctx", "cluster", "user", "ftp://x.test"},
		{"url with newline", "ctx", "cluster", "user", "https://x.test\nfoo"},
		{"url without scheme", "ctx", "cluster", "user", "x.test"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := AddNewContext(path, tc.ctx, tc.cluster, tc.url, tc.user, "tok"); err == nil {
				t.Errorf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestListContextsMissingFile(t *testing.T) {
	_, err := ListContexts(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("expected error for missing kubeconfig")
	}
}
