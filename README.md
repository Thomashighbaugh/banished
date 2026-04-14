# banished

A California-focused CCPA data broker harassment tool forked from [justvanish by AnalogJ](https://github.com/AnalogJ/justvanish). This version strips away multi-jurisdiction complexity to focus exclusively on California CCPA requests using the state's own 2025 data broker registry.

## Why This Fork Exists

The original justvanish supported multiple privacy regulations across different jurisdictions. This fork narrows the scope to solve one specific problem: sending CCPA requests to California registered data brokers without paying dubious third-party services while leveraging navigating California's bureaucratic circus to the user's advantage (for once).

**Key differentiators from upstream:**

- **California-only**: Uses only CCPA regulation and California's official 2025 data broker registry (545 registered brokers)
- **Alphabetical continuation**: Process brokers in chunks (A-M, N-Z, etc.) to avoid spam filtering if stopping and starting again later
- **GMail Integration With No OAuth complexity**: Simple Gmail app passwords instead of Google Cloud billing requirements or navigating GCloud's awful naming conventions
- **Auto-updating registry**: Pulls fresh data from California's official CSV before each run
- **Automated compliance reporting**: Identifies brokers violating CCPA email contact requirements and provides them as a list with the url for complaining to the California Attorney General
- **Anti-collection protections**: Email templates includes verbiage to preclude brokers from misusing provided identifying information

## About California's DROP System

California offers a centralized "Delete Personal Information Requests" (DROP) system at [privacyrights.ccpa.ca.gov](https://privacyrights.ccpa.ca.gov). However:

- **Verification requirements**: Only 3 email addresses and phone numbers you must verify, no help if you lost access to an old number, use more emails, etc
- **Delayed compliance**: Brokers aren't required to comply until August 1st, 2026
- **Unproven effectiveness**: No guarantee of actual data deletion or shakedown-masked-as-regulation-supported-by-large-firms-to-price-out-small-firms theater so typical of California
- **Insuring Compliance Through Redundancy**: If they comply with DROP and you send them another delete request they should tell you they don't have any information for you... right?

`Two is one and one is none` - Otis Leon Highbaugh (my grandfather may he rest in peace).

This tool serves as both a backup and verification system. If DROP actually works, brokers should either have no data to delete or confirm you're already covered by your DROP request.

## Installation & Setup

### Nix Flake Development Environment

This project uses Nix flakes for reproducible builds and development (and because I use NixOS so I am used to its quirks):

```bash
# Clone the repository
git clone https://github.com/Thomashighbaugh/banished.git
cd banished

# Enter development shell (installs Go, build tools, etc.)
nix develop

# Build the binary
go build -o banished ./cmd/banished

# Or use the flake directly
nix build
```

### Manual Build

If you don't use Nix and like to roll the dependency dice to see what error codes you might get:

```bash
# Requires Go 1.25+
go mod download
go build -o banished ./cmd/banished
```

## Gmail Configuration

This tool uses Gmail's SMTP with **app-specific passwords** instead of OAuth for several practical reasons:

**Why app passwords > OAuth:**

- No Google Cloud billing account required
- No complex client_id/client_secret management after making a "project"
- Easy revocation if compromised
- No browser attack surface for storing OAuth tokens
- Works immediately without API quotas or approval processes
- No broker retaliation for the request throwing your email or domain on a spam list for being a suspicious domain

### Setup Steps

1. **Enable 2FA on your Google account** at [myaccount.google.com/security](https://myaccount.google.com/security)

2. **Create app-specific password:**
   - Go to Account Security → App passwords
   - Select app: **Mail**
   - Select device: **Other** → Type "banished"
   - Copy the 16-character password (format: `abcd efgh ijkl mnop`)

3. **Create config.yaml:**

```yaml
user:
  first_name: "Your"
  last_name: "Name"
  email_addresses:
    - "your-email@gmail.com"
    - "alternate@gmail.com" # Optional additional emails
  mail_addresses:
    - "Your Full Address, City, CA 90210"
    - "Previous Address if you moved recently" # Optional
  phone_numbers:
    - "555-123-4567"
    - "555-987-6543" # Optional additional numbers

smtp:
  hostname: "smtp.gmail.com"
  port: 587
  username: "your-email@gmail.com"
  password: "your-16-char-app-password"
```

## Usage

### Basic Commands

```bash
# View all available commands
./banished --help

# List all California data brokers
./banished list

# Send deletion requests to all brokers
./banished delete

# Send data access requests
./banished request

# Send do-not-sell requests
./banished donotsell
```

### Alphabetical Processing (Anti-Spam Feature)

Process brokers in alphabetical chunks to avoid being flagged as spam:

```bash
# Process companies A through M (approximately 300 brokers)
./banished delete --start-from-letter A

# Continue with N through Z later (approximately 245 brokers)
./banished delete --start-from-letter N

# Or start from any specific letter
./banished delete --start-from-letter T

# Check what's left to process from M onwards
./banished list --start-from-letter M | wc -l
```

**Strategic chunking examples:**

```bash
# Split into thirds (recommended for Gmail rate limits)
./banished delete --start-from-letter A  # A-J (~180 brokers)
./banished delete --start-from-letter K  # K-R (~180 brokers)
./banished delete --start-from-letter S  # S-Z (~185 brokers)

# Daily processing
./banished delete --start-from-letter A  # Monday: A-E
./banished delete --start-from-letter F  # Tuesday: F-J
./banished delete --start-from-letter K  # Wednesday: K-P
./banished delete --start-from-letter Q  # Thursday: Q-Z
```

### Testing & Debugging

```bash
# Dry run - see what would be sent without sending emails
./banished delete --dry-run

# Test on specific broker
./banished delete --org-id acxiom-llc --dry-run

# Verbose logging
./banished delete --debug

# Preview specific alphabetical range
./banished list --start-from-letter M | head -20
```

## Information Provided in CCPA Requests

### Complete Identification Package

All CCPA email templates include comprehensive identifying information to prevent "insufficient information" excuses:

- **✅ First & Last Name**
- **✅ Email Addresses** (all configured addresses)
- **✅ Phone Numbers** (all configured numbers)
- **✅ Mailing Addresses** (all configured addresses)
- **✅ Date of Request**

### Anti-Collection Protections

**Critical legal language included in all emails:**

> "The personal information provided above is solely for the purpose of identifying any data you may hold about me and facilitating this [request type]. This information is not provided with consent for collection, use, sale, or disclosure for any other purpose whatsoever. You are prohibited from using, storing, selling, or sharing this identifying information for marketing, profiling, or any business purpose other than processing this CCPA [request]. Any use of this information beyond identifying my existing data would constitute a violation of my privacy rights."

**This prevents data brokers from:**

- Treating provided information as new data to collect
- Using contact details for marketing or profiling
- Selling your information to third parties
- Claiming "implied consent" for any other use

## Registry Automation

The tool automatically updates California's data broker registry before each run:

- **Source**: [cppa.ca.gov/data_broker_registry/registry2025.csv](https://cppa.ca.gov/data_broker_registry/registry2025.csv)
- **Size**: 545 registered data brokers (as of 2025)
- **Updates**: Parsed and converted to YAML organization files in `./data/organizations/`
- **Auto-refresh**: Runs before all commands except `update-registry`

Manual registry update:

```bash
./banished update-registry
```

## CCPA Compliance Reporting

After each run, the tool identifies brokers violating CCPA Section 1798.130(a)(1) by lacking proper email contacts:

```
⚠️  CCPA COMPLIANCE ISSUE DETECTED ⚠️

The following companies may be violating CCPA requirements by not providing
email addresses for consumer rights requests:

1. ShadyBroker Inc.
   Website: https://shadybroker.com
   Organization ID: shadybroker-inc

🔗 REPORT THESE COMPANIES:
• Consumer Complaint Form: https://oag.ca.gov/contact/consumer-complaint-against-business-or-company
• CCPA Enforcement: https://oag.ca.gov/privacy/ccpa/enforcement
```

## Rate Limiting & Anti-Spam Features

**Built-in protections to avoid spam detection:**

- **Rate limiting**: ~1 second delay between emails
- **Alphabetical chunking**: Process brokers in manageable groups
- **Resume capability**: Pick up exactly where you left off
- **Gmail-friendly**: Designed to work within Gmail's sending limits
- **Dry-run testing**: Preview everything before sending

**Recommended processing schedule:**

```bash
# Track your progress
echo "Completed A-M on $(date)" >> progress.log

# Continue where you left off
./banished delete --start-from-letter N
echo "Completed N-Z on $(date)" >> progress.log
```

## Command Options

All action commands support these options:

- `--start-from-letter LETTER`: Start processing from companies beginning with this letter (A-Z)
- `--org-id VALUE`: Process only a specific organization
- `--dry-run`: Preview mode - show what would be sent without actually sending emails
- `--debug`: Enable verbose logging

## Data Privacy & Security

- **Local processing**: All data stays on your machine
- **No third-party APIs**: Direct SMTP to brokers only
- **Config security**: `config.yaml` automatically gitignored
- **Rate limiting**: Built-in delays prevent spam detection
- **Dry-run testing**: Preview emails before sending
- **Anti-collection language**: Prevents misuse of provided identifying information

## Alternative Paid Services

If you prefer paying someone else and trust people who say "yeah you can trust me me":

- [DeleteMe](https://joindeleteme.com/)
- [Optery](https://www.optery.com)
- [OneRep](https://onerep.com/)
- [Privacy Bee](https://privacybee.com)
- [Kanary](https://www.thekanary.com/)

## Violation Reporting

**California Attorney General:**

- [Consumer Complaint Form](https://oag.ca.gov/contact/consumer-complaint-against-business-or-company)
- [CCPA Enforcement](https://oag.ca.gov/privacy/ccpa/enforcement)

**Federal Trade Commission:**

- [FTC Complaint Assistant](https://www.ftccomplaintassistant.gov)

## Development

The project structure focuses on California data brokers:

```
cmd/banished/           # Main CLI application
pkg/actions/           # Request types (delete, request, donotsell)
pkg/helpers/           # Email, templating, organization loading
data/organizations/    # 545+ YAML files for CA brokers
data/templates/        # CCPA email templates with anti-collection protections
```

Built-in features:

- Automatic registry updates from California's official source
- Rate limiting to avoid spam detection
- CCPA compliance verification and reporting
- Gmail SMTP integration with app passwords
- Alphabetical processing for large-scale operations
- Comprehensive identifying information with usage restrictions

---

> Warning
> California doesn't care about your privacy, that's marketing to get you excited for what is really a means of padding the state's budget issues caused by Sacremento's fat cats stuffing their pockets with as much of your money as will fit.
> All American politics, whatever the politicos say (they are not earnest even if you are), all operates upon the `Golden Rule` which is `he who has the gold, makes the rules`.

