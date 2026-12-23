package certificates

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"time"

	"server/configs"

	"github.com/quollix/common/quollix/api"
	u "github.com/quollix/common/utils"
	"golang.org/x/crypto/acme"
)

const CertificatChallengeNotPossibleForLocalhost = "certificate challenge is not possible for base domain 'localhost'"

type WildcardCertificateService interface {
	StartDns01Session() (*Dns01Session, *api.Dns01ChallengeInfo, error)
	FinishDns01Session(session *Dns01Session, keyAuthValues []string)
}

type WildcardCertificateServiceImpl struct {
	ConfigsRepository    configs.ConfigsRepository
	ConfigsService       configs.ConfigsService
	CertificatePersister CertificatePersister
	NetworkWaiter        NetworkWaiter
	AcmeClient           AcmeClient
	CertificateService   CertificateService
	OperationMonitor     OperationMonitor
}

func (w *WildcardCertificateServiceImpl) StartDns01Session() (*Dns01Session, *api.Dns01ChallengeInfo, error) {
	host, err := w.ConfigsService.GetBaseDomain()
	if err != nil {
		return nil, nil, err
	}

	if host == "localhost" {
		return nil, nil, u.Logger.NewError(CertificatChallengeNotPossibleForLocalhost)
	}

	sessionId := w.OperationMonitor.BeginRun("starting base and wildcard certificate generation")

	if err := w.registerAcmeAccountIfNotExist(sessionId); err != nil {
		return nil, nil, err
	}

	certificatePrivateKey, err := GenerateRsaKey()
	if err != nil {
		return nil, nil, err
	}

	w.OperationMonitor.SetOperation(sessionId, "creating order")
	order, err := w.createOrder(host)
	if err != nil {
		return nil, nil, err
	}

	w.OperationMonitor.SetOperation(sessionId, "fetching DNS-01 challenges")
	challenges, keyAuthValues, err := w.fetchDnsChallenges(order)
	if err != nil {
		return nil, nil, err
	}

	session := &Dns01Session{
		Host:           host,
		Order:          order,
		Challenges:     challenges,
		CertificateKey: certificatePrivateKey,
		Id:             sessionId,
	}

	info := &api.Dns01ChallengeInfo{
		RecordName:    acmeChallengePrefix + host,
		KeyAuthValues: keyAuthValues,
	}

	return session, info, nil
}

func (w *WildcardCertificateServiceImpl) FinishDns01Session(session *Dns01Session, keyAuthValues []string) {
	err := w.finishDns01Session(session, keyAuthValues)
	if err != nil {
		w.OperationMonitor.EndRun(session.Id, false, "DNS challenge failed: "+err.Error())
		w.NetworkWaiter.Sleep(5 * time.Minute)
		w.OperationMonitor.Clear(session.Id)
		return
	}

	w.OperationMonitor.EndRun(session.Id, true, "base and wildcard certificate generation successful")
	w.NetworkWaiter.Sleep(5 * time.Minute)
	w.OperationMonitor.Clear(session.Id)
}

func (w *WildcardCertificateServiceImpl) finishDns01Session(session *Dns01Session, keyAuthValues []string) error {
	err := w.NetworkWaiter.WaitForDnsTxtRecord(session, keyAuthValues)
	if err != nil {
		return err
	}

	for _, dnsChallenge := range session.Challenges {
		w.OperationMonitor.SetOperation(session.Id, "accepting DNS-01 challenge")
		if _, err = w.AcmeClient.Accept(dnsChallenge.Challenge); err != nil {
			return err
		}
	}

	for _, dnsChallenge := range session.Challenges {
		w.OperationMonitor.SetOperation(session.Id, "waiting for authorization")
		if err = w.NetworkWaiter.WaitForAuthorization(dnsChallenge.AuthorizationURL); err != nil {
			return err
		}
	}

	csr, err := generateAndValidateCsr(session.Host, session.CertificateKey)
	if err != nil {
		return err
	}

	return w.finalizeAndSaveCertificate(session, csr)
}

func (w *WildcardCertificateServiceImpl) registerAcmeAccountIfNotExist(sessionId int) error {
	isRegistered, err := w.ConfigsRepository.GetConfig(configs.ConfigKeys.AcmeAccountRegistered)
	if err != nil {
		return err
	}
	if isRegistered == "true" {
		return nil
	}
	w.OperationMonitor.SetOperation(sessionId, "registering ACME account")

	account := &acme.Account{}
	_, registrationError := w.AcmeClient.Register(account, func(string) bool { return true })
	if registrationError != nil {
		if acmeError, ok := registrationError.(*acme.Error); ok {
			_ = acmeError
		} else if registrationError.Error() != "acme: account already exists" {
			return u.Logger.NewError(registrationError.Error())
		}
	}

	return w.ConfigsRepository.SetConfig(configs.ConfigKeys.AcmeAccountRegistered, "true")
}

func (w *WildcardCertificateServiceImpl) createOrder(host string) (*acme.Order, error) {
	order, err := w.AcmeClient.AuthorizeOrder([]acme.AuthzID{
		{Type: "dns", Value: host},
		{Type: "dns", Value: "*." + host},
	})
	if err != nil {
		return nil, u.Logger.NewError(err.Error())
	}
	if len(order.AuthzURLs) < 2 {
		return nil, u.Logger.NewError("expected authorizations for both base and wildcard domains")
	}
	return order, nil
}

func (w *WildcardCertificateServiceImpl) fetchDnsChallenges(order *acme.Order) ([]Dns01Challenge, []string, error) {
	var challenges []Dns01Challenge
	var keyAuthValues []string

	for _, authorizationURL := range order.AuthzURLs {
		authorization, err := w.AcmeClient.GetAuthorization(authorizationURL)
		if err != nil {
			return nil, nil, u.Logger.NewError(err.Error())
		}
		if authorization.Status == acme.StatusValid {
			continue
		}
		if authorization.Status != acme.StatusPending {
			return nil, nil, u.Logger.NewError("ACME authorization is not pending or valid")
		}

		var dnsChallenge *acme.Challenge
		for _, challenge := range authorization.Challenges {
			if challenge.Type == "dns-01" {
				dnsChallenge = challenge
				break
			}
		}
		if dnsChallenge == nil {
			return nil, nil, u.Logger.NewError("DNS-01 challenge not found for base or wildcard domain")
		}

		keyAuthValue, err := w.AcmeClient.DNS01ChallengeRecord(dnsChallenge.Token)
		if err != nil {
			return nil, nil, u.Logger.NewError(err.Error())
		}

		challenges = append(challenges, Dns01Challenge{
			AuthorizationURL: authorizationURL,
			Challenge:        dnsChallenge,
		})
		keyAuthValues = append(keyAuthValues, keyAuthValue)
	}

	return challenges, keyAuthValues, nil
}

func generateAndValidateCsr(host string, certificateKey *rsa.PrivateKey) ([]byte, error) {
	csr := &x509.CertificateRequest{
		DNSNames: []string{host, "*." + host},
	}
	csrBytes, err := x509.CreateCertificateRequest(rand.Reader, csr, certificateKey)
	if err != nil {
		return nil, u.Logger.NewError("failed to generate CSR")
	}
	return csrBytes, nil
}

func (w *WildcardCertificateServiceImpl) finalizeAndSaveCertificate(session *Dns01Session, csr []byte) error {
	attempt := 0
	var certDerChain [][]byte
	err := w.NetworkWaiter.Retry("Finalize certificate issuance with Let's Encrypt", 1*time.Minute, 10*time.Minute, func() error {
		attempt++
		operation := fmt.Sprintf("finalizing certificate issuance, attempt %d", attempt)
		w.OperationMonitor.SetOperation(session.Id, operation)

		var createError error
		certDerChain, _, createError = w.AcmeClient.CreateOrderCert(session.Order.FinalizeURL, csr, true)
		return createError
	})
	if err != nil {
		return err
	}

	privateKeyDerBytes, err := x509.MarshalPKCS8PrivateKey(session.CertificateKey)
	if err != nil {
		return err
	}

	var pemBundle []byte
	for _, certDer := range certDerChain {
		pemBundle = append(pemBundle, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDer})...)
	}
	pemBundle = append(pemBundle, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateKeyDerBytes})...)

	certificateBundle, err := NewCertificateBundleFromPemBytes(pemBundle)
	if err != nil {
		return err
	}

	if err := w.CertificateService.ReplaceCertificate(certificateBundle); err != nil {
		return err
	}

	u.Logger.Info("new certificate was saved and loaded successfully")
	w.OperationMonitor.SetOperation(session.Id, "new certificate was saved and loaded successfully")
	return nil
}
