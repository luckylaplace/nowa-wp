// Package ssl provides SSL certificate management for NovaWP.
// It implements mkcert-like functionality for generating local trusted certificates.
package ssl

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"novawp/internal/platform"
)

// Manager handles SSL certificate generation and installation.
type Manager struct {
	certDir string
}

// NewManager creates a new SSL manager.
func NewManager(certDir string) *Manager {
	return &Manager{certDir: certDir}
}

// EnsureRootCA ensures the root CA exists, creating it if necessary.
func (m *Manager) EnsureRootCA() error {
	caKeyPath := filepath.Join(m.certDir, "rootCA-key.pem")
	caCertPath := filepath.Join(m.certDir, "rootCA.pem")

	// Check if CA already exists
	if _, err := os.Stat(caKeyPath); err == nil {
		if _, err := os.Stat(caCertPath); err == nil {
			return nil // CA exists
		}
	}

	// Create cert directory
	if err := os.MkdirAll(m.certDir, 0755); err != nil {
		return fmt.Errorf("failed to create cert directory: %w", err)
	}

	// Generate CA private key
	caPrivKey, err := rsa.GenerateKey(rand.Reader, 4096)
	if err != nil {
		return fmt.Errorf("failed to generate CA key: %w", err)
	}

	// Generate CA certificate
	caTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization: []string{"NovaWP Local CA"},
			CommonName:   "NovaWP Root CA",
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().AddDate(10, 0, 0), // Valid for 10 years
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            0,
	}

	caCertDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caPrivKey.PublicKey, caPrivKey)
	if err != nil {
		return fmt.Errorf("failed to create CA certificate: %w", err)
	}

	// Save CA private key
	keyFile, err := os.Create(caKeyPath)
	if err != nil {
		return fmt.Errorf("failed to create CA key file: %w", err)
	}
	defer keyFile.Close()

	if err := pem.Encode(keyFile, &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(caPrivKey)}); err != nil {
		return fmt.Errorf("failed to encode CA key: %w", err)
	}

	// Save CA certificate
	certFile, err := os.Create(caCertPath)
	if err != nil {
		return fmt.Errorf("failed to create CA cert file: %w", err)
	}
	defer certFile.Close()

	if err := pem.Encode(certFile, &pem.Block{Type: "CERTIFICATE", Bytes: caCertDER}); err != nil {
		return fmt.Errorf("failed to encode CA cert: %w", err)
	}

	return nil
}

// InstallRootCA installs the root CA to the system trust store.
func (m *Manager) InstallRootCA() error {
	caCertPath := filepath.Join(m.certDir, "rootCA.pem")

	// On Windows, use certutil to import to the Trusted Root store
	cmd := exec.Command("certutil", "-addstore", "-user", "ROOT", caCertPath)
	if platform.Manager.HideProcessWindow() {
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	}

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to install CA certificate: %w", err)
	}

	return nil
}

// GenerateCert generates a certificate for the given domain.
func (m *Manager) GenerateCert(domain string) (certPath, keyPath string, err error) {
	// Load CA
	caKeyPath := filepath.Join(m.certDir, "rootCA-key.pem")
	caCertPath := filepath.Join(m.certDir, "rootCA.pem")

	caKeyPEM, err := os.ReadFile(caKeyPath)
	if err != nil {
		return "", "", fmt.Errorf("failed to read CA key: %w", err)
	}

	caKeyBlock, _ := pem.Decode(caKeyPEM)
	caPrivKey, err := x509.ParsePKCS1PrivateKey(caKeyBlock.Bytes)
	if err != nil {
		return "", "", fmt.Errorf("failed to parse CA key: %w", err)
	}

	caCertPEM, err := os.ReadFile(caCertPath)
	if err != nil {
		return "", "", fmt.Errorf("failed to read CA cert: %w", err)
	}

	caCertBlock, _ := pem.Decode(caCertPEM)
	caCert, err := x509.ParseCertificate(caCertBlock.Bytes)
	if err != nil {
		return "", "", fmt.Errorf("failed to parse CA cert: %w", err)
	}

	// Generate server key
	serverPrivKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", "", fmt.Errorf("failed to generate server key: %w", err)
	}

	// Generate server certificate
	serialNumber, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	serverTemplate := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"NovaWP Local"},
			CommonName:   domain,
		},
		NotBefore:   time.Now(),
		NotAfter:    time.Now().AddDate(1, 0, 0), // Valid for 1 year
		KeyUsage:    x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:    []string{domain, "localhost"},
	}

	serverCertDER, err := x509.CreateCertificate(rand.Reader, serverTemplate, caCert, &serverPrivKey.PublicKey, caPrivKey)
	if err != nil {
		return "", "", fmt.Errorf("failed to create server certificate: %w", err)
	}

	// Save server key
	domainDir := filepath.Join(m.certDir, "domains")
	if err := os.MkdirAll(domainDir, 0755); err != nil {
		return "", "", fmt.Errorf("failed to create domain cert directory: %w", err)
	}

	keyPath = filepath.Join(domainDir, fmt.Sprintf("%s-key.pem", domain))
	keyFile, err := os.Create(keyPath)
	if err != nil {
		return "", "", fmt.Errorf("failed to create server key file: %w", err)
	}
	defer keyFile.Close()

	if err := pem.Encode(keyFile, &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(serverPrivKey)}); err != nil {
		return "", "", fmt.Errorf("failed to encode server key: %w", err)
	}

	// Save server certificate
	certPath = filepath.Join(domainDir, fmt.Sprintf("%s.pem", domain))
	certFile, err := os.Create(certPath)
	if err != nil {
		return "", "", fmt.Errorf("failed to create server cert file: %w", err)
	}
	defer certFile.Close()

	if err := pem.Encode(certFile, &pem.Block{Type: "CERTIFICATE", Bytes: serverCertDER}); err != nil {
		return "", "", fmt.Errorf("failed to encode server cert: %w", err)
	}

	return certPath, keyPath, nil
}

// GetCertPath returns the certificate path for a domain.
func (m *Manager) GetCertPath(domain string) (certPath, keyPath string) {
	domainDir := filepath.Join(m.certDir, "domains")
	return filepath.Join(domainDir, fmt.Sprintf("%s.pem", domain)),
		filepath.Join(domainDir, fmt.Sprintf("%s-key.pem", domain))
}

// CertExists checks if a certificate exists for a domain.
func (m *Manager) CertExists(domain string) bool {
	certPath, keyPath := m.GetCertPath(domain)
	_, err1 := os.Stat(certPath)
	_, err2 := os.Stat(keyPath)
	return err1 == nil && err2 == nil
}
