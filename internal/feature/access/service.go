package access

import (
	"context"
	"crypto/rand"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"os"
	"time"

	certv1 "k8s.io/api/certificates/v1"
	corev1 "k8s.io/api/core/v1"
	k8serrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// DefaultTTL is the lifetime of an issued client certificate.
const DefaultTTL = 8 * time.Hour

// Namespacer lists the play-area namespaces (implemented by cluster.Service).
type Namespacer interface {
	PlayNamespaces(ctx context.Context) ([]string, error)
}

// Service issues role-scoped client certificates through the Kubernetes CSR API.
type Service struct {
	kube       kubernetes.Interface
	rest       *rest.Config
	namespaces Namespacer
	bus        *events.Bus

	// TTL is the requested certificate lifetime (default DefaultTTL).
	TTL time.Duration
	// WaitTimeout bounds waiting for the signer (default 30s).
	WaitTimeout time.Duration
	// PollInterval is the signed-certificate poll period (default 500ms).
	PollInterval time.Duration
}

// New builds the access service. rc supplies the API server URL and CA.
func New(kube kubernetes.Interface, rc *rest.Config, ns Namespacer, bus *events.Bus) *Service {
	return &Service{
		kube: kube, rest: rc, namespaces: ns, bus: bus,
		TTL: DefaultTTL, WaitTimeout: 30 * time.Second, PollInterval: 500 * time.Millisecond,
	}
}

// IssueCredentials validates the caller's CSR and returns a signed,
// short-lived client certificate bound to the caller's role group.
func (s *Service) IssueCredentials(ctx context.Context, p httpx.Principal, csrPEM string) (api.ClusterCredentials, error) {
	if !p.IsPlayer() {
		return api.ClusterCredentials{}, apperr.Forbidden("only seated players receive cluster credentials")
	}
	if p.RoleID == "" {
		return api.ClusterCredentials{}, apperr.Conflict("no-role", "player has no role yet")
	}
	if !ValidID(p.PlayerID) || !ValidID(p.RoleID) {
		return api.ClusterCredentials{}, apperr.Unprocessable("invalid-identity", "player or role id is not usable in a certificate")
	}
	if _, err := parseCSR(csrPEM, p.PlayerID, p.RoleID); err != nil {
		return api.ClusterCredentials{}, err
	}
	certPEM, err := s.sign(ctx, p, csrPEM)
	if err != nil {
		return api.ClusterCredentials{}, err
	}
	ns, err := s.namespaces.PlayNamespaces(ctx)
	if err != nil {
		return api.ClusterCredentials{}, apperr.Wrap(err)
	}
	ca, err := s.caBundle()
	if err != nil {
		return api.ClusterCredentials{}, apperr.Wrap(err)
	}
	creds := api.ClusterCredentials{
		Server: s.rest.Host, CaCertificate: ca, Certificate: string(certPEM),
		Username: UserName(p.PlayerID), Groups: []string{RoleGroup(p.RoleID)},
		Namespaces: &ns, ExpiresAt: expiry(certPEM, s.ttl()),
	}
	s.audit(ctx, p, creds)
	return creds, nil
}

func (s *Service) ttl() time.Duration {
	if s.TTL < 10*time.Minute { // the API server's minimum
		return DefaultTTL
	}
	return s.TTL
}

// sign creates, approves and waits for a CertificateSigningRequest.
func (s *Service) sign(ctx context.Context, p httpx.Principal, csrPEM string) ([]byte, error) {
	secs := int32(s.ttl().Seconds())
	suffix := make([]byte, 8)
	_, _ = rand.Read(suffix)
	name := "goose-" + hex.EncodeToString(suffix)
	req := &certv1.CertificateSigningRequest{
		ObjectMeta: metav1.ObjectMeta{Name: name, Labels: map[string]string{"goose.dev/player": p.PlayerID}},
		Spec: certv1.CertificateSigningRequestSpec{
			Request: []byte(csrPEM), SignerName: certv1.KubeAPIServerClientSignerName,
			ExpirationSeconds: &secs, Usages: []certv1.KeyUsage{certv1.UsageClientAuth},
		},
	}
	csrs := s.kube.CertificatesV1().CertificateSigningRequests()
	created, err := csrs.Create(ctx, req, metav1.CreateOptions{})
	if err != nil {
		return nil, apperr.Wrap(fmt.Errorf("create csr: %w", err))
	}
	defer func() { _ = csrs.Delete(context.WithoutCancel(ctx), name, metav1.DeleteOptions{}) }()

	created.Status.Conditions = append(created.Status.Conditions, certv1.CertificateSigningRequestCondition{
		Type: certv1.CertificateApproved, Status: corev1.ConditionTrue,
		Reason: "GooseRoleAccess", Message: "approved by goose-operator for " + RoleGroup(p.RoleID),
		LastUpdateTime: metav1.Now(),
	})
	if _, err := csrs.UpdateApproval(ctx, name, created, metav1.UpdateOptions{}); err != nil {
		return nil, apperr.Wrap(fmt.Errorf("approve csr: %w", err))
	}
	return s.await(ctx, name)
}

func (s *Service) await(ctx context.Context, name string) ([]byte, error) {
	deadline := time.Now().Add(s.WaitTimeout)
	csrs := s.kube.CertificatesV1().CertificateSigningRequests()
	for {
		got, err := csrs.Get(ctx, name, metav1.GetOptions{})
		if err != nil && !k8serrors.IsNotFound(err) {
			return nil, apperr.Wrap(err)
		}
		if err == nil {
			for _, c := range got.Status.Conditions {
				if c.Type == certv1.CertificateDenied || c.Type == certv1.CertificateFailed {
					return nil, apperr.Unprocessable("csr-rejected", "cluster refused the certificate request: "+c.Message)
				}
			}
			if len(got.Status.Certificate) > 0 {
				return got.Status.Certificate, nil
			}
		}
		if time.Now().After(deadline) {
			return nil, apperr.New(504, "signer-timeout", "cluster did not sign the certificate in time")
		}
		select {
		case <-ctx.Done():
			return nil, apperr.Wrap(ctx.Err())
		case <-time.After(s.PollInterval):
		}
	}
}

// caBundle returns the cluster CA as PEM from the operator's rest config.
func (s *Service) caBundle() (string, error) {
	if len(s.rest.CAData) > 0 {
		return string(s.rest.CAData), nil
	}
	if s.rest.CAFile != "" {
		b, err := os.ReadFile(s.rest.CAFile)
		return string(b), err
	}
	return "", fmt.Errorf("operator rest config carries no cluster CA")
}

func expiry(certPEM []byte, ttl time.Duration) time.Time {
	if b, _ := pem.Decode(certPEM); b != nil {
		if c, err := x509.ParseCertificate(b.Bytes); err == nil {
			return c.NotAfter.UTC()
		}
	}
	return time.Now().UTC().Add(ttl)
}

// auditPayload is the audit event body (never contains key material).
type auditPayload struct {
	Username  string    `json:"username"`
	Groups    []string  `json:"groups"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func (s *Service) audit(ctx context.Context, p httpx.Principal, c api.ClusterCredentials) {
	if s.bus == nil {
		return
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "cluster.credentials", Actor: p.PlayerID, Visibility: "player", PlayerID: p.PlayerID,
		Payload: auditPayload{Username: c.Username, Groups: c.Groups, ExpiresAt: c.ExpiresAt},
	})
}
