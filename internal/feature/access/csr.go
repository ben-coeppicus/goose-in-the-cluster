package access

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
)

const minRSABits = 2048

// parseCSR decodes and validates a PEM PKCS#10 request: well-formed, valid
// self-signature, acceptable key strength, no SANs, and a subject that matches
// exactly what the operator expects for the caller.
func parseCSR(csrPEM, playerID, roleID string) (*x509.CertificateRequest, error) {
	block, _ := pem.Decode([]byte(csrPEM))
	if block == nil || (block.Type != "CERTIFICATE REQUEST" && block.Type != "NEW CERTIFICATE REQUEST") {
		return nil, apperr.BadRequest("invalid-csr", "csr must be a PEM CERTIFICATE REQUEST")
	}
	req, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		return nil, apperr.BadRequest("invalid-csr", "csr could not be parsed")
	}
	if err := req.CheckSignature(); err != nil {
		return nil, apperr.BadRequest("invalid-csr", "csr signature is invalid")
	}
	if err := checkKey(req.PublicKey); err != nil {
		return nil, apperr.BadRequest("weak-key", err.Error())
	}
	if len(req.DNSNames)+len(req.IPAddresses)+len(req.EmailAddresses)+len(req.URIs) > 0 {
		return nil, apperr.BadRequest("invalid-csr", "csr must not request subject alternative names")
	}
	want := ExpectedSubject(playerID, roleID)
	if req.Subject.String() != want.String() {
		return nil, apperr.Unprocessable("csr-subject-mismatch",
			"csr subject must be exactly "+want.String()).
			WithDetails(apperr.FieldDetail{Field: "csr", Reason: "expected subject " + want.String()})
	}
	return req, nil
}

func checkKey(pub any) error {
	switch k := pub.(type) {
	case *rsa.PublicKey:
		if k.N.BitLen() < minRSABits {
			return fmt.Errorf("rsa key must be at least %d bits", minRSABits)
		}
	case *ecdsa.PublicKey:
		if k.Curve.Params().BitSize < 256 {
			return fmt.Errorf("ecdsa key must be at least 256 bits")
		}
	case ed25519.PublicKey:
	default:
		return fmt.Errorf("unsupported public key type")
	}
	return nil
}
