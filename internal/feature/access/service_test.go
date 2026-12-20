package access

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"testing"
	"time"

	certv1 "k8s.io/api/certificates/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/rest"
	k8stesting "k8s.io/client-go/testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

type fakeNS struct{}

func (fakeNS) PlayNamespaces(context.Context) ([]string, error) { return []string{"play-a"}, nil }

func selfSignedPEM(t *testing.T) []byte {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "x"},
		NotBefore: time.Now(), NotAfter: time.Now().Add(8 * time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func newSvc(t *testing.T) (*Service, *fake.Clientset) {
	t.Helper()
	cs := fake.NewSimpleClientset()
	cert := selfSignedPEM(t)
	// The fake has no signer: fill status.certificate when the CSR is approved.
	cs.PrependReactor("update", "certificatesigningrequests", func(a k8stesting.Action) (bool, runtime.Object, error) {
		if a.GetSubresource() != "approval" {
			return false, nil, nil
		}
		csr := a.(k8stesting.UpdateAction).GetObject().(*certv1.CertificateSigningRequest).DeepCopy()
		csr.Status.Certificate = cert
		if err := cs.Tracker().Update(a.GetResource(), csr, ""); err != nil {
			return true, nil, err
		}
		return true, csr, nil
	})
	svc := New(cs, &rest.Config{Host: "https://k8s:6443", TLSClientConfig: rest.TLSClientConfig{CAData: []byte("CA")}}, fakeNS{}, nil)
	svc.PollInterval = time.Millisecond
	return svc, cs
}

var player = httpx.Principal{Kind: api.PrincipalPlayer, PlayerID: "01PLAYER", RoleID: "sre"}

func TestIssueHappyPath(t *testing.T) {
	svc, cs := newSvc(t)
	_, csr, err := NewCSR(player.PlayerID, player.RoleID)
	if err != nil {
		t.Fatal(err)
	}
	creds, err := svc.IssueCredentials(context.Background(), player, string(csr))
	if err != nil {
		t.Fatal(err)
	}
	if creds.Username != "goose-01PLAYER" || creds.Groups[0] != "goose:role:sre" || creds.Server != "https://k8s:6443" ||
		creds.CaCertificate != "CA" || creds.Certificate == "" || (*creds.Namespaces)[0] != "play-a" {
		t.Fatalf("unexpected creds: %+v", creds)
	}
	if time.Until(creds.ExpiresAt) < time.Hour {
		t.Fatalf("expiry too soon: %v", creds.ExpiresAt)
	}
	var created *certv1.CertificateSigningRequest
	for _, a := range cs.Actions() {
		if c, ok := a.(k8stesting.CreateAction); ok {
			created = c.GetObject().(*certv1.CertificateSigningRequest)
		}
	}
	if created == nil || created.Spec.SignerName != certv1.KubeAPIServerClientSignerName ||
		*created.Spec.ExpirationSeconds != int32(DefaultTTL.Seconds()) ||
		created.Spec.Usages[0] != certv1.UsageClientAuth {
		t.Fatalf("bad csr object: %+v", created)
	}
	if kc, err := BuildKubeconfig(creds, []byte("KEY"), "goose"); err != nil || len(kc) == 0 {
		t.Fatalf("kubeconfig: %v", err)
	}
}

func TestWrongSubjectRejected(t *testing.T) {
	svc, _ := newSvc(t)
	_, csr, _ := NewCSR("someone-else", "security") // not the caller's identity
	_, err := svc.IssueCredentials(context.Background(), player, string(csr))
	ae, ok := err.(*apperr.Error)
	if !ok || ae.Code != "csr-subject-mismatch" || len(ae.Details) == 0 {
		t.Fatalf("want subject mismatch with details, got %v", err)
	}
}

func TestBadCSR(t *testing.T) {
	svc, _ := newSvc(t)
	for _, in := range []string{"", "not pem", "-----BEGIN CERTIFICATE REQUEST-----\nAAAA\n-----END CERTIFICATE REQUEST-----\n"} {
		_, err := svc.IssueCredentials(context.Background(), player, in)
		if ae, ok := err.(*apperr.Error); !ok || ae.Status != http.StatusBadRequest {
			t.Fatalf("want 400 for %q, got %v", in, err)
		}
	}
}

func TestPlayerWithoutRole(t *testing.T) {
	svc, _ := newSvc(t)
	p := player
	p.RoleID = ""
	_, err := svc.IssueCredentials(context.Background(), p, "x")
	if ae, ok := err.(*apperr.Error); !ok || ae.Code != "no-role" {
		t.Fatalf("want no-role, got %v", err)
	}
	_, err = svc.IssueCredentials(context.Background(), httpx.Principal{Kind: api.PrincipalHost}, "x")
	if ae, ok := err.(*apperr.Error); !ok || ae.Status != http.StatusForbidden {
		t.Fatalf("want 403, got %v", err)
	}
}
