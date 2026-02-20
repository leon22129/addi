#!/bin/bash

# Exit immediately if a command exits with a non-zero status
set -e
# Exit if any command in a pipeline fails
set -o pipefail

echo "*** CICD STARTED ***"

# Common arguments for all Python scripts
COMMON_ARGS="--project=${GCP_PROJECT_ID} --instance=${VM_INSTANCE_NAME} --zone=${VM_ZONE} --account=${SERVICE_ACCOUNT}"

echo "Attempting to stop addi-service."
if ! python3 ./CICD/oslogin_service_account_ssh.py --cmd 'sudo systemctl stop addi.service' ${COMMON_ARGS}; then
    echo "ERROR: Failed to stop addi-service"
    exit 1
fi
echo "Successfully stopped addi.service"

echo "Attempting to copy config.json to /opt/addi/config.json"
if ! python3 ./CICD/oslogin_service_account_rsync.py --local-file ./config.json --remote-path /opt/addi/config.json ${COMMON_ARGS}; then
    echo "ERROR: Failed to copy config.json"
    exit 1
fi
echo "Successfully copied config.json to /opt/addi/config.json"

echo "Attempting to copy Translator to /opt/addi/Translator"
if ! python3 ./CICD/oslogin_service_account_rsync.py --local-file ./Translator --remote-path /opt/addi/Translator ${COMMON_ARGS}; then
    echo "ERROR: Failed to copy Translator"
    exit 1
fi
echo "Successfully copied Translator to /opt/addi/Translator"

echo "Attempting to start addi.service."
if ! python3 ./CICD/oslogin_service_account_ssh.py --cmd 'sudo systemctl start addi.service' ${COMMON_ARGS}; then
    echo "ERROR: Failed to start addi-service"
    exit 1
fi
echo "Successfully started addi.service."

echo "*** CICD COMPLETED ***"

# Start a simple http server to satisfy Cloud Run health checks.
python3 -m http.server 8080