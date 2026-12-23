package certificates

import "github.com/quollix/common/quollix/api"

const (
	SampleWildcardKeyAuth = "uJi0naVfLcobf2bK_t4-VkS0HFCK0U1WXkpGCGl3irE"
	SampleBaseKeyAuth     = "sample-base-domain-key-auth"
)

type WildcardCertificateServiceMock struct {
	OperationMonitor OperationMonitor
}

func (s *WildcardCertificateServiceMock) StartDns01Session() (*Dns01Session, *api.Dns01ChallengeInfo, error) {
	txtDnsRecordToCreate := &api.Dns01ChallengeInfo{
		RecordName:    acmeChallengePrefix + "localhost",
		KeyAuthValues: []string{SampleBaseKeyAuth, SampleWildcardKeyAuth},
	}
	return nil, txtDnsRecordToCreate, nil
}

func (s *WildcardCertificateServiceMock) FinishDns01Session(session *Dns01Session, keyAuthValues []string) {
	id := s.OperationMonitor.BeginRun("generating wildcard certificate for localhost")
	// do nothing
	s.OperationMonitor.EndRun(id, true, "finished sample base and wildcard certificate generation successfully")
}
