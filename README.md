# justvanish

This is a fork from [justvanish by AnalogJ](https://github.com/AnalogJ/justvanish) with emphasis on using the CCPA (California residents or those [domiciled](https://www.dol.gov/agencies/oalj/PUBLIC/BLACK_LUNG/REFERENCES/REGULATIONS/0725.0231) in California)

This fork also focuses on using a gmail account to provide the emailing access the asshats in data brokage legal departments will report your custom domain email as spam, same with your pissmail, disroot, [insert whatever email services provider or host] or whatever if they can and you won't ever hear about it while at least Google loves to rub your face in banhammering you enough you can bet they will tell you all about it.

The gmail integration uses App Passwords you provide in the config.yaml and BOOM! You have to get it from account.google.com (just type app passwords in the search on the page and then call it whatever you want, copy the password to the config.yaml and enter your email account in the obvious location etc). This is much easier for me and you then messing with client_ids, client_secrets, etc which requires a billing account on google cloud services whereas this is available to everyone without all the unnecessary extra attack surface giving them your credit/debit card implies, not to mention how browsers really want to save those to your sync accounts...

This fork is also pulling in the California Data Broker Registry as the source of new or updated emails, making the list of emails in this repo or after running this program locally an up-to-date list of any legit US data brokers that leverages the state of California's excessive and money hungry bureaucracy to your advantage for once (if you ever owe them money or give them the impression they can get some from you, you know what I am talking about already. They will pick you up by the ankle and shake you for loose pennies...)

> "But California Let's You Submit 1 Request to All Current and Future Firms Listed On the Data Brokers Registry"

Yes, DROP is a thing and yes I have also filled it out, but - "Two is one and one is none" - My grandfather Otis Leon Highbaugh (may he rest in peace, he was a great and wise man I was lucky to have in my life). - 1 request per 45 days (if it worked why would it even have such a limit on repetition instead of one submission per person ever like the Do Not Call Registry) - My name is on the Do Not Call List but I get telemarketers calling me still, they just don't ask for me by name any more. - DROP only allows 3 emails which you have to verify (what if you have more or lost access to one or several? Drop request only lists 3 you can verify) - DROP only allows phone numbers that you can verify (what if you changed your number and can't verify the old one?) - DROP is a centralized database controlled by California (both making the long term access to those emails or enforcement of those rules dubious at best and run by people with union reps that prevent them for getting fired even killing and maiming people on the clock like MUNI that has a union lawyer that will sue before you get out of the hospital if the MUNI bus **hits you**) - Something tells me this was motivated by Data Brokers lobbying for it, so doubtless back holes and other legal exploits probably exist in its structural composition that will enable the continued collection, sale, proliferation of your data by data brokers if this is all you do, probably why its there - If a listed firm did delete my data based on the DROP request, they should respond to my email saying they do not have my information to delete or have my name on their DROp compliance list already...right?

> Warning
> If you are a California resident and you trust the state government in any way, you are either being willfully ignorant or naive. If the state seems to be acting in your benefit, it is because something is not obvious to you and at best you can **maybe** use the nightmare that is the California bureaucracy to your advantage temporarily and keep your expectations low. CCPA is a revenue mechanism dressed up as consumer protection. The absurd tobacco laws are a means of solicitng the tobacco and vape lobbies to grease more pockets in Sacremento dressed up as protecting children. Look at how the state has crippled its native cannabis industry....

## Goals (of this fork)

- Make life easier for Tom (me) without paying some VPN company or other service with obvious potential conflicts of interest in protecting my privacy that is running a chain of automation scripts under the hood that only need to employ anyone and charge for the service because of how sloppy and fickle those scripts are.
- Use `go` to create something I will actually use and thus have need to tinker with
- maximize my limited bargaining power as an individual using computational resources to increase my productivity and reduce the need for context shifting and the mental burden of lingering to-dos
- Leverage California's absurd dystopian bureaucracy and the reality in practice that most companies are adverse to lawsuits thus excessively compliant with the threats of the law even if in practice that law will do nothing to help me to my advantage
  - in using the registry that the state is paying to maintain and requiring of legal brokers conducting business in the US and hoping to keep doing so legally
  - in using the shakedown for lawsuit money the state is using as one of several means of padding its unsustainable spending on projects that never seem to finish or make anything but new projects to blow money on
  - exercise my "rights" that I know are fictional but they have to play along with to some degree so the average busy person stays busy working so they can stuff their pockets with those people's money pretending that's somehow a benefit to those poor fools.

### Not Goals

- change the world, start a social movement, change the economy etc.
  - it just won't happen anyway, most people really just don't care about these things or if they do, not for more than 5 minutes
  - its a lot of time, energy and work I would rather invest in living my own life meaningfully
- Do more than tolerate the presence of upstream features for other jurisdictions so long as they are not problematic. Again my vision is limited to my use case, if it benefits you then I am glad and open to pull requests but not investing in the naunces of EU law unless issued a work visa and moving to Europe unexpectedly.
- Making a GUI, Web Extension, Windows or macOS version
  - I use Linux, prefer terminal for interacting with my system and for the scope of this app (sending CCPA request emails) it makes the most sense
  - I don't have a macOS system to test macOS apps with (VMs are painfully slow, Hackintosh is painfully tedious to set up and I don't have a second system to use) but if you want to buy me one we can talk
  - Windows, even as a VM, tries to force flash my system BIOS back to the version patching out my access to Advanced BIOS, any computer that comes with Windows I almost always either keep it with bare minimum drive space as a dual boot to add options to my bootloader menu or wipe it off after writing down the key on paper. If you prefer, great I am glad you are happy, I don't and don't work with it.
  - On Linux I use Nix, there is a flake in this repo to run build and run the program I use, you are welcome to use it if you use nix/NixOS but if it doesn't work on Ubuntu/Fedora/Arch, that's too bad you are free to fork it.

### Step 2: Set up Gmail App-Specific Password

JustVanish uses Gmail's SMTP to send emails to data brokers. You'll need to create an app-specific password:

1. **Enable 2-Step Verification** on your Google account:
   - Go to [Google Account Security](https://myaccount.google.com/security)
   - Enable "2-Step Verification" if not already enabled

2. **Create an App-Specific Password**:
   - Still in Account Security, find "App passwords"
   - Select app: **Mail**
   - Select device: **Other** → Type "JustVanish"
   - Google will generate a 16-character password (format: `abcd efgh ijkl mnop`)

3. **Update your config.yaml**:
   - Replace `your-app-specific-password` with the 16-character password from step 2
   - Replace `your-email@gmail.com` with your actual Gmail address

## Usage

Then you can run JustVanish with the relevant mode/action (`request`, `delete`, `donotsell`, etc)

```bash
# View available commands
./justvanish --help

COMMANDS:
   list         List all known organizations that store your personal information
   request      Request a copy of your personal information stored by data brokers, government agencies and other organizations
   delete       Request the deletion of your personal information from data brokers & other organizations
   donotsell    Request that organizations restrict the collection & sale of your personal information
   help, h      Shows a list of commands or help for one command

# View options for a specific command
./justvanish request --help

# List all known data brokers
./justvanish list

# Send data access requests to all applicable data brokers
./justvanish request

# Send deletion requests to all applicable data brokers
./justvanish delete

# Send do-not-sell/opt-out requests to all applicable data brokers
./justvanish donotsell

# Use filters to target specific organizations or regulation types
./justvanish delete --regulation-type ccpa --org-type databroker
```

### Command Options

All commands support these common options:

- `--regulation-type value`: Filter by regulation type (default: "ccpa")
- `--org-type value`: Filter by organization type
- `--org-id value`: Filter by specific organization id
- `--dry-run`: Preview mode - show what would be sent without actually sending emails
- `--debug`: Enable verbose logging

## Security Notes

- **Configuration Security**: Your `config.yaml` file contains sensitive information (personal details and Gmail app-specific password). This file is automatically added to `.gitignore` to prevent accidental commits to version control.

- **App-Specific Passwords**: Using Gmail app-specific passwords is more secure than OAuth for this use case, as they can be easily revoked if compromised and don't require storing complex OAuth tokens.

- **No Data Collection**: JustVanish runs entirely locally on your machine. No personal information is sent to any servers other than the data brokers you're contacting directly.

# What about ...?

### What about paid options?

- [Association of National Advertisers](https://www.ana.net/content/show?id=thedmaorg-redirect)
- [Brand Yourself](https://brandyourself.com/)
- [DeleteMe](https://joindeleteme.com/)
- [EasyOptOuts](https://easyoptouts.com/)
- [IDX Privacy](https://www.idx.us/idx-privacy)
- [Kanary](https://www.thekanary.com/)
- [OneRep](https://onerep.com/)
- [Optery](https://www.optery.com)
- [Privacy Bee](https://privacybee.com)
- [Privacy Pros](https://privacypros.io/)
- [Reputation Defender](https://www.reputationdefender.com/)
- [Spartacus](https://spartacus.com)

# Violations?

- https://www.ftccomplaintassistant.gov/?utm_source=takeaction#crnt&panel1-1
-
- https://ec.europa.eu/info/law/law-topic/data-protection/reform/rights-citizens/redress/what-should-i-do-if-i-think-my-personal-data-protection-rights-havent-been-respected_en
-

# Digital Rights Requests & Fulfillment

- [Data Rights Protocol](https://github.com/consumer-reports-digital-lab/data-rights-protocol)
- [Global Privacy Control](https://globalprivacycontrol.org/)
- https://github.com/privacy-tech-lab/gpc-optmeowt
-

# References

- Logo: [Ghost by Royyan Wijaya](https://thenounproject.com/icon/ghost-1358159/)
