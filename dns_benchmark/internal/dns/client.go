package dns

import (
	"dns/internal/model"
	"time"

	"github.com/miekg/dns"
)


type Client struct {
	client	*dns.Client
	timeout	time.Duration
}

func NewClient(timeout time.Duration) *Client {
	return &Client{
		client: new(dns.Client),
		timeout: timeout,
	}
}

func (c *Client) Resolve(server model.DNSServer, domain string) model.SingleResult{
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), dns.TypeA)

	start := time.Now()
	resp, _, err :=c.client.Exchange(msg, server.Address())
	latency := time.Since(start)

	result := model.SingleResult{
		Server: server,
		Domain: model.TestDomain{Domain: domain},
		Latency: latency,
		Error: err,
	}

	if err != nil || len(resp.Answer) == 0 {
		result.IsBlocked = true
		result.ResolvedIP = "NXDOMAIN"
		return result
	}

	if a, ok := resp.Answer[0].(*dns.A); ok {
		ip := a.A.String()
		result.ResolvedIP = ip
		result.IsBlocked = (ip == "0.0.0.0" || ip == "127.0.0.1")
	} else {
		result.IsBlocked = true
		result.ResolvedIP = "NO_A_RECORD"
	}

	return result
}

