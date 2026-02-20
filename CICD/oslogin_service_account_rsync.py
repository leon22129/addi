#!/usr/bin/env python

"""
Script to copy files to a remote instance using Rsync with sudo using OS Login for authentication.
Based on the Google Cloud OS Login SSH example.
"""

import argparse
import subprocess
import time
import uuid
from google.cloud import oslogin_v1
import requests
import os

# Reuse these constants from the original script
SERVICE_ACCOUNT_METADATA_URL = (
    "http://metadata.google.internal/computeMetadata/v1/instance/"
    "service-accounts/default/email"
)
HEADERS = {"Metadata-Flavor": "Google"}

# Reuse the execute and create_ssh_key functions from the original script
def execute(cmd, cwd=None, capture_output=False, env=None, raise_errors=True):
    """
    Run an external command (wrapper for Python subprocess).
    """
    print(f"Running command: {cmd}")
    process = subprocess.run(
        cmd,
        cwd=cwd,
        stdout=subprocess.PIPE if capture_output else subprocess.DEVNULL,
        stderr=subprocess.STDOUT,
        text=True,
        env=env,
        check=raise_errors,
    )
    output = process.stdout
    returncode = process.returncode

    if returncode:
        print(f"Command returned error status {returncode}")
        if capture_output:
            print(f"With output: {output}")

    return returncode, output

def create_ssh_key(oslogin_client, account, expire_time=300):
    """
    Generates a temporary SSH key pair and apply it to the specified account.
    """
    private_key_file = f"/tmp/key-{uuid.uuid4()}"
    execute(["ssh-keygen", "-t", "rsa", "-N", "", "-f", private_key_file])

    with open(f"{private_key_file}.pub") as original:
        public_key = original.read().strip()

    # Expiration time is in microseconds.
    expiration = int((time.time() + expire_time) * 1000000)

    request = oslogin_v1.ImportSshPublicKeyRequest()
    request.parent = account
    request.ssh_public_key.key = public_key
    request.ssh_public_key.expiration_time_usec = expiration

    print(f"Setting key for {account}...")
    oslogin_client.import_ssh_public_key(request)

    # Let the key properly propagate
    time.sleep(5)

    return private_key_file

def run_rsync(local_file, remote_path, private_key_file, username, hostname):
    """
    Copies a file to a remote system using Rsync with sudo.
    
    Args:
        local_file: path to the local file to be copied
        remote_path: destination path on the remote system
        private_key_file: private SSH key to be used for authentication
        username: username to be used for authentication
        hostname: hostname of the machine you want to copy the file to
        
    Returns:
        Output of the executed command
    """
    rsync_command = [
        "rsync",
        "-avz",  # archive mode, verbose, compress
        "-e", f"ssh -i {private_key_file} -o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null",
        "--rsync-path", "sudo rsync",  # Use sudo on the remote side
        local_file,
        f"{username}@{hostname}:{remote_path}"
    ]
    
    print(f"Running rsync command: {' '.join(rsync_command)}")
    tries = 0
    while tries < 3:
        try:
            rsync = subprocess.run(
                rsync_command,
                shell=False,
                stdout=subprocess.PIPE,
                stderr=subprocess.STDOUT,
                text=True,
                check=True,
                env={"SSH_AUTH_SOCK": ""},
                timeout=60,  # Timeout for file transfer
            )
        except (subprocess.CalledProcessError, subprocess.TimeoutExpired) as err:
            time.sleep(10)
            tries += 1
            if tries == 3:
                if isinstance(err, subprocess.CalledProcessError):
                    print(
                        f"Failed to run rsync command (return code: {err.returncode}. Output received: {err.output}"
                    )
                else:
                    print("Failed to run rsync - timed out.")
                raise err
        else:
            return rsync.stdout

def main(
    local_file,
    remote_path,
    project,
    instance=None,
    zone=None,
    account=None,
    hostname=None,
):
    """
    Orchestrates secure file transfer to Google Cloud instances using OS Login authentication.
    
    This function handles the complete workflow for copying files to remote Google Cloud instances:
    creates temporary SSH credentials via OS Login API, establishes secure connection, transfers
    files with sudo privileges using rsync, and performs cleanup of temporary keys.
    
    The function supports both automatic hostname resolution (using instance/zone/project) and
    direct hostname specification for flexible deployment scenarios.

    Args:
        local_file: path to the local file to be copied
        remote_path: destination path on the remote system
        project: name of the project in which the remote instance is hosted
        instance: name of the remote system instance
        zone: zone in which the remote system resides. I.e. us-west3-a
        account: account to be used for authentication
        hostname: hostname of the remote system
    """
    # Check if local file exists
    if not os.path.isfile(local_file):
        print(f"Error: Local file '{local_file}' does not exist.")
        return

    # Create the OS Login API object
    oslogin = oslogin_v1.OsLoginServiceClient()

    # Identify the service account ID if it is not already provided
    account = (
        account or requests.get(SERVICE_ACCOUNT_METADATA_URL, headers=HEADERS).text
    )

    if not account.startswith("users/"):
        account = f"users/{account}"

    # Create a new SSH key pair and associate it with the service account
    private_key_file = create_ssh_key(oslogin, account)
    try:
        # Using the OS Login API, get the POSIX username from the login profile
        # for the service account
        profile = oslogin.get_login_profile(name=account)
        username = profile.posix_accounts[0].username

        # Create the hostname of the target instance using the instance name,
        # the zone where the instance is located, and the project that owns the
        # instance
        hostname = hostname or f"{instance}.{zone}.c.{project}.internal"

        # Copy the file to the remote instance using rsync with sudo
        result = run_rsync(local_file, remote_path, private_key_file, username, hostname)

        # Print the command line output from rsync
        if result:
            print(result)
        print(f"Successfully copied {local_file} to {username}@{hostname}:{remote_path}")
        
    finally:
        # Shred the private key and delete the pair
        execute(["shred", private_key_file])
        execute(["rm", private_key_file])
        execute(["rm", f"{private_key_file}.pub"])

if __name__ == "__main__":
    parser = argparse.ArgumentParser(
        description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter
    )
    parser.add_argument("--local-file", required=True, help="Path to the local file to be copied")
    parser.add_argument("--remote-path", required=True, help="Destination path on the remote system")
    parser.add_argument("--project", required=True, help="Your Google Cloud project ID")
    parser.add_argument("--zone", help="The zone where the target instance is located")
    parser.add_argument("--instance", help="The target instance for the rsync command")
    parser.add_argument("--account", help="The service account email")
    parser.add_argument(
        "--hostname",
        help="The external IP address or hostname for the target instance",
    )
    args = parser.parse_args()

    main(
        args.local_file,
        args.remote_path,
        args.project,
        instance=args.instance,
        zone=args.zone,
        account=args.account,
        hostname=args.hostname,
    )