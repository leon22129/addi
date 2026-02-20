# ADDI CICD Deployment

This repository contains the CI/CD pipeline for deploying the ADDI Translation Service to the target environment using GitHub Actions, Google Cloud Run, and automated VM deployment.

## Overview

The deployment process follows these steps:

1. **Manual Trigger**: GitHub Action is triggered manually via workflow dispatch
2. **Build & Push**: Dockerfile builds the Go binary and pushes to Google Artifact Registry
3. **Cloud Run Deployment**: Deploys containerized application to Google Cloud Run
4. **VM Deployment**: Cloud Run container SSHs to target VM and uses rsync to deploy files
5. **Service Management**: Stops, updates, and restarts the addi.service systemd service

## Authentication Approach

The deployment uses **Google Cloud OS Login** for secure authentication:

- **Workload Identity Federation**: GitHub Actions authenticates using workload identity provider
- **Service Account**: Uses the service account configured in the workflow environment
- **OS Login SSH Keys**: Temporary SSH key pairs are generated and associated with the service account
- **Automatic Key Management**: SSH keys are automatically created, used, and securely deleted after deployment

This approach eliminates the need to store SSH private keys and provides secure, auditable access to the target VM.

## Prerequisites

Before running the deployment, ensure the following prerequisites are met:

### Target VM Configuration

The target VM must have:

#### Required Directory Structure

```bash
sudo mkdir /opt/addi
```

#### Install Microsoft Speech SDK Library

Install Microsoft Speech SDK Library

```bash
cd /opt/addi
sudo mkdir speechsdk
sudo wget -O SpeechSDK-Linux.tar.gz https://aka.ms/csspeech/linuxbinary
sudo tar --strip 1 -xzf SpeechSDK-Linux.tar.gz -C speechsdk/
```

Create and add the following line to `/etc/ld.so.conf.d/addi.conf`.

```
/opt/addi/speechsdk/lib/x64
```

Update the Library cache

```bash
sudo ldconfig
```

#### Systemd Service Configuration

Create `/etc/systemd/system/addi.service`:

```ini
[Unit]
Description=ADDI Translation Service
After=network.target

[Service]
Type=simple
Restart=on-failure
RestartSec=5s
WorkingDirectory=/opt/addi

Environment=GCP_PROJECT=<GCP_PROJECT_ID>
Environment=SECRET_NAME=<SECRET_NAME>

ExecStart=/opt/addi/Translator \
        --config=/opt/addi/config.json \
        --secret=true

User=root
Group=root

[Install]
WantedBy=multi-user.target
```

Enable the service:

```bash
sudo systemctl daemon-reload
sudo systemctl enable addi.service
```

### Google Cloud Configuration

#### IAM Permissions

The service account requires the following roles:

- `roles/compute.osLogin` - For OS Login SSH access
- `roles/compute.instanceAdmin.v1` - For VM instance access
- `roles/secretmanager.secretAccessor` - For accessing configuration secrets
- `roles/run.developer` - For Cloud Run deployment

#### OS Login Configuration

Enable OS Login on the target VM:

```bash
gcloud compute instances add-metadata <VM_INSTANCE_NAME> \
    --zone=<VM_ZONE> \
    --metadata enable-oslogin=TRUE
```

## Deployment Process Details

### Build Stage

- Checks out source code
- Authenticates with Google Cloud using Workload Identity
- Fetches configuration from Secret Manager
- Builds Docker image with Go binary
- Pushes image to Artifact Registry

### Cloud Run Deployment

- Deploys containerized application to Cloud Run
- Configures service account and VPC connectivity
- Enables CPU boost for performance

### Check Cloud Run Logs

```bash
gcloud run services logs read <GAR_CICD_SERVICE> --region=<REGION>
```

### VM Deployment (via Cloud Run)

The Cloud Run container executes the following steps:

1. **Stop Service**: `sudo systemctl stop addi.service`
2. **Deploy Config**: Rsync `config.json` to `/opt/addi/config.json`
3. **Deploy Binary**: Rsync `Translator` binary to `/opt/addi/Translator`
4. **Start Service**: `sudo systemctl start addi.service`
5. **Health Check**: Starts HTTP server for Cloud Run health checks

## Monitoring

### Check Service Status

On the target VM:

```bash
sudo systemctl status addi.service
sudo journalctl -u addi.service -f
```

## References

- https://cloud.google.com/compute/docs/oslogin/set-up-oslogin
- https://cloud.google.com/compute/docs/tutorials/service-account-ssh
- https://github.com/GoogleCloudPlatform/python-docs-samples/blob/main/compute/oslogin/oslogin_service_account_ssh.py
