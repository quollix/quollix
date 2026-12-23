package certificates

import (
	"crypto/rsa"

	"golang.org/x/crypto/acme"
)

type Dns01Session struct {
	Host           string
	Order          *acme.Order
	Challenges     []Dns01Challenge
	CertificateKey *rsa.PrivateKey
	Id             int
}

type Dns01Challenge struct {
	AuthorizationURL string
	Challenge        *acme.Challenge
}
