package service

// startOpenAIEncryptedRecoveryBody prepares the encrypted-content recovery body
// while the upstream round trip is in flight, so a multi-megabyte request does
// not pay that decode between the upstream response headers and the first byte
// relayed to the client. The returned function yields the prepared result.
func startOpenAIEncryptedRecoveryBody(body []byte) func() ([]byte, error) {
	var (
		recovery []byte
		err      error
	)
	done := make(chan struct{})
	go func() {
		defer close(done)
		recovery, err = prepareOpenAIEncryptedRecoveryBody(body)
	}()
	return func() ([]byte, error) {
		<-done
		return recovery, err
	}
}
