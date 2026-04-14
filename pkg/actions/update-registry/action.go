package updateregistry

import (
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Thomashighbaugh/banished/pkg/config"
	"github.com/Thomashighbaugh/banished/pkg/models"
	"github.com/fatih/color"
	"github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

type UpdateRegistryAction struct {
	logger        *logrus.Entry
	configuration config.Interface
}

type DataBrokerEntry struct {
	BusinessName     string `csv:"business_name"`
	DBAName          string `csv:"dba_name"`
	Website          string `csv:"website"`
	EmailAddress     string `csv:"email_address"`
	PrivacyPolicyURL string `csv:"privacy_policy_url"`
	DataRequestURL   string `csv:"data_request_url"`
	OptOutURL        string `csv:"opt_out_url"`
	Address          string `csv:"address"`
	City             string `csv:"city"`
	State            string `csv:"state"`
	ZipCode          string `csv:"zip_code"`
	Phone            string `csv:"phone"`
}

type OrganizationConfig struct {
	OrganizationName string                           `yaml:"organization_name"`
	Website          string                           `yaml:"website,omitempty"`
	Contact          models.OrganizationConfigContact `yaml:"contact"`
	OrganizationType []string                         `yaml:"organization_type"`
	Regulation       []string                         `yaml:"regulation"`
	Notes            string                           `yaml:"notes,omitempty"`
	LastUpdated      time.Time                        `yaml:"last_updated,omitempty"`
}

func New(logger *logrus.Entry, configuration config.Interface) (UpdateRegistryAction, error) {
	return UpdateRegistryAction{
		logger:        logger,
		configuration: configuration,
	}, nil
}

func (a *UpdateRegistryAction) Start() error {
	a.logger.Info("Starting California data broker registry update...")

	// Download the CSV data
	csvData, err := a.downloadCSV()
	if err != nil {
		return fmt.Errorf("failed to download registry data: %w", err)
	}

	// Parse the CSV data
	entries, err := a.parseCSV(csvData)
	if err != nil {
		return fmt.Errorf("failed to parse CSV data: %w", err)
	}

	a.logger.Infof("Found %d data broker entries in the registry", len(entries))

	// Convert to organization configs and save
	updated := 0
	created := 0
	skipped := 0

	for _, entry := range entries {
		if strings.TrimSpace(entry.BusinessName) == "" {
			skipped++
			continue
		}

		orgID := a.generateOrgID(entry.BusinessName)
		orgConfig := a.convertToOrgConfig(entry)

		existed, err := a.saveOrganization(orgID, orgConfig)
		if err != nil {
			a.logger.Warnf("Failed to save organization %s: %v", orgID, err)
			skipped++
			continue
		}

		if existed {
			updated++
		} else {
			created++
		}
	}

	color.Green("✓ Registry update completed successfully!")
	fmt.Printf("  • Created: %d new organizations\n", created)
	fmt.Printf("  • Updated: %d existing organizations\n", updated)
	fmt.Printf("  • Skipped: %d invalid entries\n", skipped)

	return nil
}

func (a *UpdateRegistryAction) downloadCSV() ([]byte, error) {
	a.logger.Info("Downloading California CPPA data broker registry...")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get("https://cppa.ca.gov/data_broker_registry/registry2025.csv")
	if err != nil {
		return nil, fmt.Errorf("failed to download CSV: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP request failed with status: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	a.logger.Infof("Successfully downloaded %d bytes of registry data", len(data))
	return data, nil
}

func (a *UpdateRegistryAction) parseCSV(data []byte) ([]DataBrokerEntry, error) {
	reader := csv.NewReader(strings.NewReader(string(data)))

	// Read and skip the first row if it looks like metadata
	firstRow, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV first row: %w", err)
	}

	// Check if the first row looks like metadata (contains many empty or "If not answered" strings)
	emptyOrMetadata := 0
	for _, cell := range firstRow {
		if strings.TrimSpace(cell) == "" || strings.Contains(strings.ToLower(cell), "if not answered") {
			emptyOrMetadata++
		}
	}

	var header []string
	if emptyOrMetadata > len(firstRow)/2 {
		// This is likely a metadata row, read the actual header
		a.logger.Debugf("Skipping metadata row, reading actual header")
		header, err = reader.Read()
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV header after metadata row: %w", err)
		}
	} else {
		// This is the actual header row
		header = firstRow
	}

	a.logger.Debugf("CSV header columns: %v", header[:5]) // Show first 5 columns to avoid log spam

	// Map header columns to indices - handle the actual column names from CPPA
	colMap := make(map[string]int)
	for i, col := range header {
		cleanCol := strings.ToLower(strings.TrimSpace(col))
		// Map various possible column names to our expected keys
		switch {
		case (strings.Contains(cleanCol, "data broker") && strings.Contains(cleanCol, "name") && !strings.Contains(cleanCol, "dba")) || cleanCol == "data broker name:":
			colMap["business_name"] = i
			a.logger.Debugf("Found business_name column at index %d: %s", i, col)
		case strings.Contains(cleanCol, "doing business as") || strings.Contains(cleanCol, "dba"):
			colMap["dba_name"] = i
			a.logger.Debugf("Found dba_name column at index %d: %s", i, col)
		case strings.Contains(cleanCol, "primary website"):
			colMap["website"] = i
			a.logger.Debugf("Found website column at index %d: %s", i, col)
		case strings.Contains(cleanCol, "primary contact email") || strings.Contains(cleanCol, "contact email"):
			colMap["email_address"] = i
			a.logger.Debugf("Found email_address column at index %d: %s", i, col)
		case strings.Contains(cleanCol, "primary phone") || strings.Contains(cleanCol, "phone number"):
			colMap["phone"] = i
			a.logger.Debugf("Found phone column at index %d: %s", i, col)
		case strings.Contains(cleanCol, "primary street address") || (strings.Contains(cleanCol, "address") && !strings.Contains(cleanCol, "email")):
			colMap["address"] = i
			a.logger.Debugf("Found address column at index %d: %s", i, col)
		case strings.Contains(cleanCol, "city") && !strings.Contains(cleanCol, "redwood"):
			colMap["city"] = i
			a.logger.Debugf("Found city column at index %d: %s", i, col)
		case strings.Contains(cleanCol, "state") && !strings.Contains(cleanCol, "street"):
			colMap["state"] = i
			a.logger.Debugf("Found state column at index %d: %s", i, col)
		case strings.Contains(cleanCol, "zip"):
			colMap["zip_code"] = i
			a.logger.Debugf("Found zip_code column at index %d: %s", i, col)
		case strings.Contains(cleanCol, "exercise their ca consumer privacy act rights") || strings.Contains(cleanCol, "privacy rights") || strings.Contains(cleanCol, "exercise their privacy"):
			colMap["privacy_policy_url"] = i
			a.logger.Debugf("Found privacy_policy_url column at index %d: %s", i, col)
		}
	}

	a.logger.Debugf("Final column mapping: %+v", colMap)

	var entries []DataBrokerEntry
	rowCount := 0

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			a.logger.Warnf("Error reading CSV row %d: %v", rowCount, err)
			continue
		}
		rowCount++

		entry := DataBrokerEntry{}

		// Safely extract values using column mapping
		if idx, ok := colMap["business_name"]; ok && idx < len(record) {
			entry.BusinessName = strings.TrimSpace(record[idx])
		}
		if idx, ok := colMap["dba_name"]; ok && idx < len(record) {
			entry.DBAName = strings.TrimSpace(record[idx])
		}
		if idx, ok := colMap["website"]; ok && idx < len(record) {
			entry.Website = a.cleanURL(strings.TrimSpace(record[idx]))
		}
		if idx, ok := colMap["email_address"]; ok && idx < len(record) {
			entry.EmailAddress = strings.TrimSpace(record[idx])
		}
		if idx, ok := colMap["privacy_policy_url"]; ok && idx < len(record) {
			entry.PrivacyPolicyURL = a.cleanURL(strings.TrimSpace(record[idx]))
		}
		if idx, ok := colMap["phone"]; ok && idx < len(record) {
			entry.Phone = strings.TrimSpace(record[idx])
		}
		if idx, ok := colMap["address"]; ok && idx < len(record) {
			entry.Address = strings.TrimSpace(record[idx])
		}
		if idx, ok := colMap["city"]; ok && idx < len(record) {
			entry.City = strings.TrimSpace(record[idx])
		}
		if idx, ok := colMap["state"]; ok && idx < len(record) {
			entry.State = strings.TrimSpace(record[idx])
		}
		if idx, ok := colMap["zip_code"]; ok && idx < len(record) {
			entry.ZipCode = strings.TrimSpace(record[idx])
		}

		// Debug first few entries
		if rowCount <= 3 {
			a.logger.Debugf("Row %d parsed entry: BusinessName='%s', Email='%s', Website='%s'",
				rowCount, entry.BusinessName, entry.EmailAddress, entry.Website)
		}

		entries = append(entries, entry)
	}

	a.logger.Debugf("Total rows processed: %d", rowCount)
	return entries, nil
}

func (a *UpdateRegistryAction) cleanURL(url string) string {
	if url == "" {
		return ""
	}

	// Add https:// if no protocol is specified
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	return url
}

func (a *UpdateRegistryAction) generateOrgID(businessName string) string {
	// Convert to lowercase and replace spaces/special chars with hyphens
	re := regexp.MustCompile(`[^a-zA-Z0-9]+`)
	id := re.ReplaceAllString(strings.ToLower(businessName), "-")

	// Remove leading/trailing hyphens
	id = strings.Trim(id, "-")

	return id
}

func (a *UpdateRegistryAction) convertToOrgConfig(entry DataBrokerEntry) OrganizationConfig {
	// Use business name or DBA name, preferring business name
	name := entry.BusinessName
	if name == "" {
		name = entry.DBAName
	}

	notes := "Data broker registered with California Privacy Protection Agency"
	if entry.DBAName != "" && entry.DBAName != entry.BusinessName {
		notes += fmt.Sprintf(" (DBA: %s)", entry.DBAName)
	}

	// Create contact information
	contact := models.OrganizationConfigContact{}

	// Add email contact if available
	if entry.EmailAddress != "" {
		contact.AddEmail(entry.EmailAddress, []string{"delete.ccpa", "request.ccpa", "donotsell.ccpa"})
	}

	// Add form contacts for various URLs
	if entry.DataRequestURL != "" {
		contact.AddWebsiteForm(entry.DataRequestURL, []string{"ccpa"})
	}
	if entry.OptOutURL != "" {
		contact.AddWebsiteForm(entry.OptOutURL, []string{"ccpa"})
	}
	if entry.PrivacyPolicyURL != "" {
		contact.AddWebsiteForm(entry.PrivacyPolicyURL, []string{"ccpa"})
	}

	return OrganizationConfig{
		OrganizationName: name,
		Website:          entry.Website,
		Contact:          contact,
		OrganizationType: []string{"data_broker"},
		Regulation:       []string{"ccpa"},
		Notes:            notes,
		LastUpdated:      time.Now(),
	}
}

func (a *UpdateRegistryAction) saveOrganization(orgID string, config OrganizationConfig) (existed bool, err error) {
	// Determine the data directory path
	dataDir := "./data/organizations"
	if !filepath.IsAbs(dataDir) {
		wd, err := os.Getwd()
		if err != nil {
			return false, fmt.Errorf("failed to get working directory: %w", err)
		}
		dataDir = filepath.Join(wd, dataDir)
	}

	orgPath := filepath.Join(dataDir, orgID+".yaml")

	// Check if organization already exists
	existed = false
	if _, err := os.Stat(orgPath); err == nil {
		existed = true

		// If updating existing, preserve any custom configurations
		existingData, err := os.ReadFile(orgPath)
		if err != nil {
			a.logger.Warnf("Failed to read existing organization file %s: %v", orgPath, err)
		} else {
			var existingConfig OrganizationConfig
			if err := yaml.Unmarshal(existingData, &existingConfig); err == nil {
				// Merge configurations - keep existing data but update registry fields
				config = a.mergeConfigs(existingConfig, config)
			}
		}
	}

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(orgPath), 0755); err != nil {
		return existed, fmt.Errorf("failed to create directory: %w", err)
	}

	// Marshal to YAML
	yamlData, err := yaml.Marshal(config)
	if err != nil {
		return existed, fmt.Errorf("failed to marshal YAML: %w", err)
	}

	// Write to file
	if err := os.WriteFile(orgPath, yamlData, 0644); err != nil {
		return existed, fmt.Errorf("failed to write file: %w", err)
	}

	if existed {
		a.logger.Debugf("Updated organization: %s", orgID)
	} else {
		a.logger.Debugf("Created organization: %s", orgID)
	}

	return existed, nil
}

func (a *UpdateRegistryAction) mergeConfigs(existing, new OrganizationConfig) OrganizationConfig {
	// Start with the new config
	merged := new

	// Preserve any non-registry types from existing config
	if len(existing.OrganizationType) > 0 {
		typeMap := make(map[string]bool)
		for _, t := range new.OrganizationType {
			typeMap[t] = true
		}

		// Add any existing types that aren't already present
		for _, t := range existing.OrganizationType {
			if !typeMap[t] && t != "data_broker" {
				merged.OrganizationType = append(merged.OrganizationType, t)
			}
		}
	}

	// Merge regulations - preserve existing non-CCPA regulations
	if len(existing.Regulation) > 0 {
		regMap := make(map[string]bool)
		for _, r := range new.Regulation {
			regMap[r] = true
		}

		// Add any existing regulations that aren't already present
		for _, r := range existing.Regulation {
			if !regMap[r] && r != "ccpa" {
				merged.Regulation = append(merged.Regulation, r)
			}
		}
	}

	// Merge contact information - preserve existing contacts and add new ones
	if len(existing.Contact.Email) > 0 || len(existing.Contact.Mail) > 0 || len(existing.Contact.Form) > 0 {
		// For now, keep the new contact info but this could be enhanced to merge contacts
		// This is a simple approach that favors the registry data
	}

	return merged
}
