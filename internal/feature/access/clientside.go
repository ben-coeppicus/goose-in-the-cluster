package access

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"fmt"

	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// NewCSR generates a P-256 key pair and a PKCS#10 CSR whose subject is
// ExpectedSubject(playerID, roleID). The private key never leaves the caller.
func NewCSR(playerID, roleID string) (keyPEM, csrPEM []byte, err error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("generate key: %w", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal key: %w", err)
	}
	tmpl := &x509.CertificateRequest{Subject: ExpectedSubject(playerID, roleID)}
	csrDER, err := x509.CreateCertificateRequest(rand.Reader, tmpl, key)
	if err != nil {
		return nil, nil, fmt.Errorf("create csr: %w", err)
	}
	keyPEM = pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	csrPEM = pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: csrDER})
	return keyPEM, csrPEM, nil
}

// BuildKubeconfig assembles a kubeconfig (single cluster/user/context) from
// issued credentials and the locally held private key. The context is
// namespaced to the first play namespace, when known.
func BuildKubeconfig(creds api.ClusterCredentials, keyPEM []byte, contextName string) ([]byte, error) {
	if contextName == "" {
		contextName = "goose"
	}
	cfg := clientcmdapi.NewConfig()
	cfg.Clusters[contextName] = &clientcmdapi.Cluster{
		Server: creds.Server, CertificateAuthorityData: []byte(creds.CaCertificate),
	}
	cfg.AuthInfos[contextName] = &clientcmdapi.AuthInfo{
		ClientCertificateData: []byte(creds.Certificate), ClientKeyData: keyPEM,
	}
	ctx := &clientcmdapi.Context{Cluster: contextName, AuthInfo: contextName}
	if creds.Namespaces != nil && len(*creds.Namespaces) > 0 {
		ctx.Namespace = (*creds.Namespaces)[0]
	}
	cfg.Contexts[contextName] = ctx
	cfg.CurrentContext = contextName
	return clientcmd.Write(*cfg)
}
