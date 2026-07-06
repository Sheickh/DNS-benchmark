package source

import (
	"bufio"
	"dns/internal/model"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func LoadDomains(dataDir string) ([]model.TestDomain, error) {
	categories := map[string]string{
		"malware_domains.txt": "malware",
		"ads_domains.txt": "ads",
		"tracking_domains.txt": "tracking",
	}

	var domains []model.TestDomain

	for fileName, category := range categories {
		path := filepath.Join(dataDir, fileName)
		file, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", fileName, err)
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			domains = append(domains, model.TestDomain{
				Domain: line,
				Category: category,
			})
		}
		if err := scanner.Err(); err != nil {
    		return nil, fmt.Errorf("scan %s: %w", fileName, err)
		}
	}
	return domains, nil
}