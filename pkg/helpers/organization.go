package helpers

import (
	"fmt"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/Thomashighbaugh/banished/data"
	"github.com/Thomashighbaugh/banished/pkg/models"
	"gopkg.in/yaml.v3"
)

type OrganizationListFilter struct {
	OrganizationId  string
	StartFromLetter string
}

func OrganizationList(filter *OrganizationListFilter) ([]string, error) {
	filteredOrganizationIds := []string{}
	processedOrgIds := make(map[string]bool) // Track to avoid duplicates

	if filter != nil && len(filter.OrganizationId) > 0 {
		//an organization id was provided, filter to this exactly
		// Check both embedded and local filesystem
		_, err := data.Organizations.Open(path.Join("organizations", fmt.Sprintf("%s.yaml", filter.OrganizationId)))
		if err != nil {
			// Try local filesystem
			localPath := fmt.Sprintf("./data/organizations/%s.yaml", filter.OrganizationId)
			if _, err := os.Stat(localPath); err != nil {
				return nil, err
			}
		}
		filteredOrganizationIds = append(filteredOrganizationIds, filter.OrganizationId)
		return filteredOrganizationIds, nil
	} else {
		// returning (possibly filtered) list of organization ids

		// Collect all organization files from both sources
		allOrgFiles := []string{}

		// Get embedded organizations
		organizationFileEntries, err := data.Organizations.ReadDir("organizations")
		if err != nil {
			return nil, err
		}

		for _, entry := range organizationFileEntries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".yaml") {
				orgId := strings.TrimSuffix(entry.Name(), ".yaml")
				if !processedOrgIds[orgId] {
					processedOrgIds[orgId] = true
					allOrgFiles = append(allOrgFiles, orgId)
				}
			}
		}

		// Get local organizations (and add any new ones)
		if localEntries, err := os.ReadDir("./data/organizations"); err == nil {
			for _, entry := range localEntries {
				if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".yaml") {
					orgId := strings.TrimSuffix(entry.Name(), ".yaml")
					if !processedOrgIds[orgId] {
						processedOrgIds[orgId] = true
						allOrgFiles = append(allOrgFiles, orgId)
					}
				}
			}
		}

		for _, orgId := range allOrgFiles {
			// Since this is CCPA-only for California data brokers, no filtering needed
			filteredOrganizationIds = append(filteredOrganizationIds, orgId)
		}
	}

	//sort the list for consistency (and eventually support --continue)
	sort.Strings(filteredOrganizationIds)

	// Apply start-from-letter filter if specified
	if filter != nil && len(filter.StartFromLetter) > 0 {
		startLetter := strings.ToLower(filter.StartFromLetter)
		var filteredFromLetter []string

		for _, orgId := range filteredOrganizationIds {
			firstChar := strings.ToLower(string(orgId[0]))
			// Include organizations starting from the specified letter onwards
			if firstChar >= startLetter {
				filteredFromLetter = append(filteredFromLetter, orgId)
			}
		}
		filteredOrganizationIds = filteredFromLetter
	}

	return filteredOrganizationIds, nil
}

func OrganizationConfig(organizationId string) (*models.OrganizationConfig, error) {
	if !strings.HasSuffix(organizationId, ".yaml") {
		organizationId += ".yaml"
	}

	var orgYamlConfig []byte
	var err error

	// First try local filesystem
	localPath := fmt.Sprintf("./data/organizations/%s", organizationId)
	if _, err := os.Stat(localPath); err == nil {
		orgYamlConfig, err = os.ReadFile(localPath)
	} else {
		// Fallback to embedded
		orgYamlConfig, err = data.Organizations.ReadFile(fmt.Sprintf("organizations/%s", organizationId))
	}

	if err != nil {
		return nil, err
	}

	var orgConfig models.OrganizationConfig

	err = yaml.Unmarshal(orgYamlConfig, &orgConfig)
	if err != nil {
		return nil, err
	}
	return &orgConfig, err
}
