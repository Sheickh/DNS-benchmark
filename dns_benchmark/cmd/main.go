package main

import (
	"dns/internal/cheker"
	"dns/internal/dns"
	"dns/internal/model"
	"dns/internal/output"
	"dns/internal/source"
	"fmt"
	"os"
	"time"
)

func main() {
	client := dns.NewClient(2 * time.Second)

	dataDir := "data"
	if len(os.Args) > 1 {
		dataDir = os.Args[1]
	}

	domains, err := source.LoadDomains(dataDir)
	if err != nil {
		fmt.Printf("Ошибка загрузки доменов: %v\n", err)
        fmt.Println("Создай файлы в папке data/: malware_domains.txt, ads_domains.txt, tracking_domains.txt")
        os.Exit(1)
	}

	servers := []model.DNSServer{
		{IP: "8.8.8.8", Port: 53, Name: "Google DNS"},
		{IP: "1.1.1.2", Port: 53, Name: "Cloudflare Anti-Malware"},
		{IP: "9.9.9.9", Port: 53, Name: "Quad9"},
		{IP: "94.140.14.14", Port: 53, Name: "AdGuard DNS"},
		{IP: "208.67.222.123", Port: 53, Name: "OpenDNS FamilyShield"},
	}

	c := cheker.New(client)
	result := c.CheckServers(servers, domains)

	output.PrintResults(result)
}