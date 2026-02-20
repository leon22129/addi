# Translator

V2V Translation

# Table of Contents

<!-- toc -->

- [Pre-Requisites](#pre-requisites)
  - [gcloud cli Setup](#gcloud-cli-setup)
  - [Install Microsoft Speech SDK in Almalinux](#install-microsoft-speech-sdk-in-almalinux)
  - [LinPhone Desktop Configuration](#linphone-desktop-configuration)
- [Configuration Management](#configuration-management)
- [Run ADDI Service (Debug Mode)](#run-addi-service-debug-mode)
  - [Run via Debug Mode](#addi-service-debug-mode)
  - [Calling ADDI via LinPhone Desktop (Debug Mode)](#calling-addi-via-linphone-desktop-debug-mode)
- [Run ADDI Service (Local Database Mode)](#run-addi-service-local-database-mode)
  - [Setup Local MySQL Server](#setup-local-mysql-server)
  - [Creating Configuration](#creating-configuration)
  - [Run via Local Database Mode](#addi-service-local-database-mode)
  - [Calling ADDI via LinPhone Desktop (Local Database Mode)](#calling-addi-via-linphone-desktop-local-database-mode)
- [Deploying to Google Cloud Compute Engine](#deploying-to-google-cloud-compute-engine)
  - [ADDI QA 1](#addi-qa1)
  - [ADDI QA 2](#addi-qa2)
  - [ADDI QA 3](#addi-qa3)
  - [ADDI QA 4](#addi-qa4)
  - [ADDI DEMO](#addi-demo)
  - [ADDI UAT 1](#addi-uat1)

<!-- tocstop -->

## Pre-Requisites

The user running the app needs to be part of any of the following security groups:

- `addi-dev@ttec.com` - this group is for Application Developers roles already configured in the group:

```
Cloud Translation API User
Compute Admin
Compute OS Login
IAP-secured Tunnel User
Secret Manager Admin
Service Usage Consumer
```

- `addi-qa@ttec.com` - this group is for QAs with roles already configured in the group:

```
Cloud SQL Studio User
Cloud SQL Viewer
Cloud Translation API User
Compute Admin
Compute OS Login
IAP-secured Tunnel User
Logs View Accessor
Secret Manager Secret Accessor
Secret Manager Viewer
Service Usage Consumer
```

> NOTE: If the user is not part of any of the group, raise a ticket through AskNow.

### gcloud cli Setup

- Install the [gcloud cli](https://cloud.google.com/sdk/docs/install) on your machine
- If running ADDI within WSL (AlmaLinux), ensure the gcloud CLI is installed within WSL

Run the following commands in your terminal (use WSL if that's where you're running ADDI):

> IMPORTANT: Due to TTEC policy enforced on gcloud cli authentication, you will have to do this step every ~24 hours.

```bash
# Login to your Google account
gcloud auth login

# Set the project
gcloud config set project <project-id>

# Set up application default credentials
gcloud auth application-default login
```

> **Note**: Replace `<project-id>` with actual project Id values:
>
> - addi-dev-2cf1
> - addi-demo-bdbf
> - addi-qa-776d

### Install Microsoft Speech SDK in Almalinux

```bash
sudo dnf update
sudo dnf install alsa-lib ca-certificates openssl wget gcc
```

Now, inside addi root folder

```bash
export SPEECHSDK_ROOT="$HOME/speechsdk"
mkdir -p "$SPEECHSDK_ROOT"
# wget -O SpeechSDK-Linux.tar.gz https://aka.ms/csspeech/linuxbinary
tar --strip 1 -xzf SpeechSDK-Linux.tar.gz -C "$SPEECHSDK_ROOT"
```

### LinPhone Desktop Configuration

You will need to setup LinPhone Desktop if you wanted to call the ADDI Service running locally on your machine.

- Disable GlobalProtect VPN
- Install LinPhone Desktop `https://linphone.org/releases`
- Ensure you have an active input/output device (mic/speakers)

1. **Audio Codecs**

   - Disable all audio codecs except for PCMU
   - Path: Audio → Audio Codecs

2. **Encryption Settings**

   - Set Encryption dropdown to None
   - Path: Calls & Chat → Encryption → None

3. **Application Encryption**

   - Disable "Encrypt all the application"
   - Path: Advanced → VFS → Disabled

4. **IPv6 Configuration (if needed)**
   - If your SIP address is an IPv6 address (check in SIP Accounts → SIP Address):
     - Either configure this to be an IPv4 address, OR
     - Disable IPv6: Network → Allow IPv6 → Disabled

---

## Configuration Management

ADDI supports two configuration management approaches:

### Local Configuration (useSecretMgr: false)
- **Default behavior** - maintains backward compatibility
- All configuration parameters are loaded from local `config.json` file

### Centralized Configuration (useSecretMgr: true)
- Configuration parameters are loaded from GCP Secret Manager
- Only the `useSecretMgr` flag is required in local `config.json`
- Requires environment variables: `GCP_PROJECT_ID` and `SECRET_NAME`

**Environment Variables Required (when useSecretMgr: true):**
```bash
export GCP_PROJECT_ID="your-project-id"
export SECRET_NAME="your-secret-name"
```

**Minimal config.json (when useSecretMgr: true):**
```json
{
  "useSecretMgr": true
}
```

---

## Configuration Troubleshooting

### Common Configuration Issues

**Missing Environment Variables (when useSecretMgr: true):**
- Error: "GCP_PROJECT_ID environment variable not set"
- Solution: Ensure both `GCP_PROJECT_ID` and `SECRET_NAME` environment variables are exported

**Secret Manager Authentication:**
- Error: "Failed to authenticate with GCP Secret Manager"
- Solution: Run `gcloud auth application-default login`

**Configuration Loading:**
- Check logs for messages indicating configuration source (local vs. Secret Manager)
- Verify environment variables are set correctly
- Ensure GCP authentication is configured

# Verify environment variables
echo $GCP_PROJECT_ID
echo $SECRET_NAME
```

---

## Run ADDI Service (Debug Mode)

> **Note**: Debug mode loads the hardcoded configurations.

Modify `config.json` and set the `use_db` property to `false` and `useSecretMgr` to configure how the application loads its configuration:

- When `useSecretMgr` is `false`: All configuration is loaded from the local `config.json` file (existing behavior)
- When `useSecretMgr` is `true`: Configuration is loaded from GCP Secret Manager using environment variables

Example:

```json
{
  "useSecretMgr": false,
  "use_db": false,
  "db_ip": "localhost",
  "db_port": "3306",
  "db_user": "root",
  "db_pass": "",
  "db_schema": "Addi",
  "LogMaxTotalSize": "20GB",
  "LogMaxFileSize": "1GB",
  "LogDirectory": "./logs",
  "LogFilenamePattern": "service-%Y%m%d-%H%M%S.log",
  "LogRetentionDays": 30,
  "LogLevel": "info",
  "MaskIPAddress": "<your-local-ip-address>",
  "LocalIPAddress": "<your-local-ip-address>",
  "LocalPort": 5060,
  "ListenIPAddress": "0.0.0.0",
  "GCP_PROJECT_ID": "addi-dev-2cf1",
  "SECRET_NAME": "addi_server"
}
```

### ADDI Service (Debug Mode)

Run the following command.

```bash
export GCP_PROJECT_ID=<project-id>
export SECRET_NAME=<secret-name>       # Replace <secret-name> with `addi_server`
export SECRET_VERSION=<secret-version> # You can specify a version, but if not, it will default to "latest".
export ADDI_SPOOF_TRUNK=true           # Set this to true for testing purposes
./run.sh -debug=true -rbac=false       # This will run the ADDI Service in debug mode and without RBAC
```

> **Note**:
>
> - Replace `<project-id>` with the same project Id used in the previous step.
> - The Local IP Address is the local IP Address in the logs.
>   Example:

  <pre> May  2 17:08:57.442436 INF Media IP Address Set ip=172.17.47.217</pre>

In the above example log, local IP address would be `172.17.47.217`

### Calling ADDI via LinPhone Desktop (Debug Mode)

- You can spoof the SIP Trunk you are trying to connect to changing the `Device Name` in your LinPhone Desktop settings.
- Go to `Settings` → `Advanced` → `Device Name`
- Set the `Device Name` to the SIP Trunk you are trying to connect to by adding `ADDI_SPOOF_TRUNK:local`

  > Example: `ADDI_SPOOF_TRUNK:local`

  > Note: The `local` here is the map key of the SIPTrunk in the Load_SipTrunks() function. You can change it to whatever you want, but ensure it exists in the hardcoded SIPTrunks map in the code.

- Once you have set the `Device name`, you can now call the ADDI Service using LinPhone Desktop.

![alt text](linphone-debug-mode.png)

- From the home screen
- Enter a SIP Address number to dial in the search bar.  
  Example SIP Address: 123@**172.17.47.217**
- Click the call icon or hit enter

---

## Run ADDI Service (Local Database Mode)

Follow the steps below to run the the ADDI Service using local database configurations.

### Setup Local MySQL Server

- Setup your local MySQL Server instance
- Create a database (this will be used in the `config.json` file in the next step)
- Create a database user (this will be used in the `config.json` file in the next step.

### Creating Configuration

For you to create configurations, you need to run the ADDI Web UI (Frontend).

**See repository: https://github.com/TTEC-Engage-Digital/addi-ui to setup your local ADDI Web UI environment.**

### ADDI Service (Local Database Mode)

Modify `config.json` and set the following properties:

- `use_db`: Set to `true` to enable database connectivity
- `useSecretMgr`: Configure how the application loads its configuration:
  - When `false`: All configuration is loaded from the local `config.json` file (existing behavior)
  - When `true`: Configuration is loaded from GCP Secret Manager using environment variables

Example:

```json
{
  "useSecretMgr": false,
  "use_db": true,
  "db_ip": "localhost", // this can be whatever IP Address your local MySQL Database is running on
  "db_port": "3306", // this can be whatever port your local MySQL Database is running on
  "db_user": "root", // this can be whatever username your local MySQL Database is using
  "db_pass": "", // this can be whatever password your local MySQL Database is using
  "db_schema": "Addi", // this can be whatever schema your local MySQL Database is using
  "LogMaxTotalSize": "20GB",
  "LogMaxFileSize": "1GB",
  "LogDirectory": "./logs",
  "LogFilenamePattern": "service-%Y%m%d-%H%M%S.log",
  "LogRetentionDays": 30,
  "LogLevel": "info",
  "MaskIPAddress": "<your-local-ip-address>", // this is your local IP Address
  "LocalIPAddress": "<your-local-ip-address>", // this is your local IP address
  "LocalPort": 5060,
  "ListenIPAddress": "0.0.0.0",
  "GCP_PROJECT_ID": "addi-dev-2cf1",
  "SECRET_NAME": "addi_server"
}
```

Run the following command.

```bash
export GCP_PROJECT_ID=<project-id>
export SECRET_NAME=<secret-name>       # Replace <secret-name> with `addi_server`
export SECRET_VERSION=<secret-version> # You can specify a version, but if not, it will default to "latest".
export ADDI_SPOOF_TRUNK=true           # Set this to true for testing purposes
./run.sh -rbac=false                   # This will run the ADDI Service in local database mode and without RBAC
```

> **Note**:
>
> - Replace `<project-id>` with the same project Id used in the previous step.

### Calling ADDI via LinPhone Desktop (Local Database Mode)

- You can spoof the SIP Trunk you are trying to connect to changing the `Device Name` in your LinPhone Desktop settings.
- Go to `Settings` → `Advanced` → `Device Name`
- Set the `Device Name` to the SIP Trunk you are trying to connect to by adding `ADDI_SPOOF_TRUNK:{SIP-TRUNK-UUID}`

  > Example: `ADDI_SPOOF_TRUNK:57c20d2d-084f-49a8-80ac-80d1f8ae5af8`

  > Note: The SIP-TRUNK-UUID here is the `uuid` from the `sip_trunks` table.

- Once you have set the `Device name`, you can nw call the ADDI Service using LinPhone Desktop.

![alt text](linphone-local-db-mode.png)

- From the home screen
- Enter a SIP Address number to dial in the search bar: `<phone_number>@MediaIPAddress`
- Example SIP Address: `+12345678901@172.17.47.217`

  > Note:
  >
  > - The phone number here is the `directory.phone_number` from the `directory` table.
  > - The MediaIPAddress is your local IP Address that you specified in the `config.json` file.

- Click the call icon or hit enter

---

## Deploying to Google Cloud Compute Engine

You can select the branch you wish to deploy via the Github Actions.

### ADDI QA1

- Deploy manually via [Deploy to QA1](https://github.com/TTEC-Engage-Digital/addi/actions/workflows/deploy_to_qa.yml).
- Choose the branch you want to deploy
- Click "Run workflow"

### ADDI QA2

- Deploy manually via [Deploy to QA2](https://github.com/TTEC-Engage-Digital/addi/actions/workflows/deploy_to_qa2.yml).
- Choose the branch you want to deploy
- Click "Run workflow"

### ADDI QA3

- Deploy manually via [Deploy to QA3](https://github.com/TTEC-Engage-Digital/addi/actions/workflows/deploy_to_qa3.yml).
- Choose the branch you want to deploy
- Click "Run workflow"

### ADDI QA4

- Deploy manually via [Deploy to QA4](https://github.com/TTEC-Engage-Digital/addi/actions/workflows/deploy_to_qa4.yml).
- Choose the branch you want to deploy
- Click "Run workflow"

### ADDI DEMO

- **IMPORTANT**: Only fully vetted QA branch that has passed all testing should be deployed to DEMO.
- Deploy manually via [Deploy to DEMO](https://github.com/TTEC-Engage-Digital/addi/actions/workflows/deploy_to_demo.yml).
- Choose the branch you want to deploy
- Click "Run workflow"

### ADDI UAT1

- **IMPORTANT**: Only fully vetted QA branch that has passed all testing should be deployed to UAT1.
- Deploy manually via [Deploy to UAT1](https://github.com/TTEC-Engage-Digital/addi/actions/workflows/deploy_to_uat1.yml).
- Choose the branch you want to deploy
- Click "Run workflow"
