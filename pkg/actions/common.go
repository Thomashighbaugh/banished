package actions

import (
	"fmt"
	"github.com/Thomashighbaugh/banished/pkg/config"
	"github.com/Thomashighbaugh/banished/pkg/helpers"
	"github.com/Thomashighbaugh/banished/pkg/models"
	"github.com/sirupsen/logrus"
	"strings"
)

type CommonAction struct {
	Logger        *logrus.Entry
	Configuration config.Interface
	ActionType    string
}

type NonCompliantCompany struct {
	Name    string
	Website string
	OrgId   string
}

func (a *CommonAction) Start() error {
	orgList, err := helpers.OrganizationList(&helpers.OrganizationListFilter{
		OrganizationId:  a.Configuration.GetString("action.org-id"),
		StartFromLetter: a.Configuration.GetString("action.start-from-letter"),
	})
	if err != nil {
		return err
	}

	// get user Configuration (from config file)
	var userConfig models.UserConfig
	err = a.Configuration.UnmarshalKey("user", &userConfig)
	if err != nil {
		return err
	}

	var smtpConfig *models.SmtpConfig
	// get smtp Configuration (from config file)
	if a.Configuration.GetBool("action.dry-run") {
		//TODO: this should come from user specified CONFIG, for now we're going to create a test account
		a.Logger.Warnf("WARNING: JustVanish is running in dry-run mode, no emails are actually sent")
		a.Logger.Warnf("Instead they are all captured by https://ethereal.email/")
		a.Logger.Warnf("An 'ethereal.credentials.json' file will be created with test credentials")

		smtpConfig, err = helpers.EmailTestSmtpConfig()
		if err != nil {
			return err
		}
	} else {
		smtpConfig = a.Configuration.SmtpConfig()
	}

	// Track companies without email addresses for CCPA compliance reporting
	var nonCompliantCompanies []NonCompliantCompany
	emailsSent := 0

	// find Configuration for each organization
	for _, orgId := range orgList {
		orgConfig, err := helpers.OrganizationConfig(orgId)
		if err != nil {
			return err
		}

		// Check if organization has appropriate email contact for this action
		hasValidEmail := false
		for _, emailContact := range orgConfig.Contact.Email {
			// Check if this email supports the current action type
			for _, usage := range emailContact.Usage {
				// Since this is CCPA-only, match against action.ccpa format
				if usage == a.ActionType+".ccpa" {
					hasValidEmail = true
					break
				}
			}
			if hasValidEmail {
				break
			}
		}

		if !hasValidEmail {
			a.Logger.Warnf("skipping company (%s), no email contact found for %s", orgConfig.OrganizationName, a.ActionType+".ccpa")

			// Track companies without email for CCPA compliance reporting
			nonCompliantCompanies = append(nonCompliantCompanies, NonCompliantCompany{
				Name:    orgConfig.OrganizationName,
				Website: orgConfig.Website,
				OrgId:   orgId,
			})
			continue
		}

		//generate template
		emailContent, err := helpers.TemplatePopulate(
			orgId,
			"ccpa", // Always use CCPA since it's California-specific
			a.ActionType,
			&userConfig,
			orgConfig,
		)
		if err != nil {
			return err
		}

		err = helpers.EmailSend(smtpConfig, &userConfig, orgConfig, "ccpa", a.ActionType, emailContent)
		if err != nil {
			return err
		}

		emailsSent++
	}

	// Display summary and CCPA non-compliance report
	a.displaySummary(emailsSent, nonCompliantCompanies)

	return nil
}

func (a *CommonAction) displaySummary(emailsSent int, nonCompliantCompanies []NonCompliantCompany) {
	fmt.Printf("\n" + strings.Repeat("=", 60) + "\n")
	fmt.Printf("SUMMARY\n")
	fmt.Printf(strings.Repeat("=", 60) + "\n")
	fmt.Printf("Emails sent: %d\n", emailsSent)

	if len(nonCompliantCompanies) > 0 {
		fmt.Printf("Companies lacking email contacts: %d\n\n", len(nonCompliantCompanies))

		fmt.Printf("⚠️  CCPA COMPLIANCE ISSUE DETECTED ⚠️\n\n")
		fmt.Printf("The following companies may be violating CCPA requirements by not providing\n")
		fmt.Printf("email addresses for consumer rights requests:\n\n")

		for i, company := range nonCompliantCompanies {
			fmt.Printf("%d. %s\n", i+1, company.Name)
			if company.Website != "" {
				fmt.Printf("   Website: %s\n", company.Website)
			}
			fmt.Printf("   Organization ID: %s\n", company.OrgId)
			fmt.Println()
		}

		fmt.Printf("Under CCPA Section 1798.130(a)(1), businesses must provide at least two methods\n")
		fmt.Printf("for consumers to submit requests, including email if the business communicates\n")
		fmt.Printf("with consumers primarily by email.\n\n")

		fmt.Printf("🔗 REPORT THESE COMPANIES:\n")
		fmt.Printf("You can report CCPA violations to the California Attorney General:\n")
		fmt.Printf("• Consumer Complaint Form: https://oag.ca.gov/contact/consumer-complaint-against-business-or-company\n")
		fmt.Printf("• CCPA Enforcement: https://oag.ca.gov/privacy/ccpa/enforcement\n\n")

		fmt.Printf("📋 ADDITIONAL RESOURCES:\n")
		fmt.Printf("• CCPA Regulations: https://oag.ca.gov/privacy/ccpa\n")
		fmt.Printf("• Data Broker Registry: https://cppa.ca.gov/databrokerregistry\n\n")
	} else if len(nonCompliantCompanies) > 0 {
		fmt.Printf("Companies lacking email contacts: %d\n", len(nonCompliantCompanies))
		fmt.Printf("(No compliance reporting available for non-CCPA regulation types)\n")
	}

	fmt.Printf(strings.Repeat("=", 60) + "\n")
}
