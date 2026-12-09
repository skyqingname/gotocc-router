package service

import "github.com/LuckyKuang/sub2api-plus/internal/pkg/accountbalance"

// A relay account is an API-key account whose base URL is another gateway, not
// the provider. Such a site answers behind a reverse proxy whose HTTP/2 stream
// window (64 KB on a default nginx) paces a request body by round trip time: a
// large conversation uploads at a few hundred KB per second. HTTP/1.1 has no
// stream window, so the body moves at the speed of the TCP connection.
// Accounts that talk to the provider itself keep the provider's HTTP/2
// transport.

const HTTPUpstreamProfileOpenAIRelay HTTPUpstreamProfile = "openai_relay"

func openAIUpstreamProfile(account *Account) HTTPUpstreamProfile {
	if accountbalance.OpenAIRelayUpstreamHTTP1 && account != nil && account.IsOpenAIApiKey() && !isOfficialOpenAIModelsBaseURL(account.GetOpenAIBaseURL()) {
		return HTTPUpstreamProfileOpenAIRelay
	}
	return HTTPUpstreamProfileOpenAI
}
