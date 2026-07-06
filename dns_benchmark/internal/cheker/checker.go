package cheker

import (
	"dns/internal/dns"
	"dns/internal/model"
	"time"
)

type Checker struct {
	client *dns.Client
}

func New(client *dns.Client) *Checker {
	return &Checker{client: client}
}

func (c *Checker) CheckServers(servers []model.DNSServer, domains []model.TestDomain) model.CheckResult {
	result := model.CheckResult{
		Timestamp: time.Now(),
	}

	for _, server := range servers {
		serverResult := c.checkServer(server, domains)
		result.Servers = append(result.Servers, serverResult)
	}

	return result
}

func (c *Checker) checkServer(server model.DNSServer, domains []model.TestDomain) model.ServerResult {
	result := model.ServerResult{
		Server: server,
	}

	categories := groupByCategory(domains)

	for category, categoryDomains := range categories {
		catResult := c.checkCategory(server, category, categoryDomains)
		result.Categories = append(result.Categories, catResult)
		result.TotalBlocked += catResult.BlocedCount
		result.TotalTested += catResult.TotalCount
	}
	
	if result.TotalTested > 0 {
		result.OverallPercent = float64(result.TotalBlocked) / float64(result.TotalTested) * 100
	}

	return result
}

func (c *Checker) checkCategory(server model.DNSServer, category string, domains []model.TestDomain) model.CategoryResult {
	result := model.CategoryResult {
		Server: server,
		Category: category,
	}

	for _, domain := range domains {
		single := c.client.Resolve(server, domain.Domain)
		single.Domain = domain
		result.Results = append(result.Results, single)

		if single.IsBlocked {
		result.BlocedCount++
		} else {
			result.PassedCount++
		}
		result.TotalCount++
	}
	
	if result.TotalCount > 0 {
		result.BlockedPercent = float64(result.BlocedCount) / float64(result.TotalCount) * 100
	}

	return result
}

func groupByCategory(domains []model.TestDomain) map[string][]model.TestDomain {
	gorups := make(map[string][]model.TestDomain)
	for _, d := range domains {
		gorups[d.Category] = append(gorups[d.Category], d)
	}
	return gorups
}
