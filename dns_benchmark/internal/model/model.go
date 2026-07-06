package model

import (
	"fmt"
	"time"
)

type DNSServer struct {
	IP			string
	Port		int
	Name		string
	Location	string
}

type TestDomain struct {
	Domain		string
	Category	string
}

type SingleResult struct {
	Server		DNSServer
	Domain 		TestDomain
	IsBlocked	bool
	ResolvedIP	string
	Latency		time.Duration
	Error		error
}

type CategoryResult struct {
	Server			DNSServer
	Category 		string
	TotalCount		int
	BlocedCount		int
	PassedCount		int
	BlockedPercent	float64
	avgLatency		time.Duration
	Results			[]SingleResult
}

type ServerResult struct {
	Server			DNSServer
	Categories		[]CategoryResult
	TotalBlocked	int
	TotalTested		int
	OverallPercent	float64
}

type CheckResult struct {
	Servers 	[]ServerResult
	Timestamp	time.Time
}

func (s DNSServer) Address() string {
	return fmt.Sprintf("%s:%d", s.IP, s.Port)
}