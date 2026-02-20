
INSTALL

Add the OpenSIPS YUM Repository:
OpenSIPS provides official YUM repositories. You'll need to install the release package for the version of OpenSIPS you intend to use. It's generally recommended to use the latest stable Long-Term Support (LTS) version or the latest stable version.

As of early 2025, OpenSIPS 3.4 is a stable LTS version, and 3.5 is also available. You can find the specific repository RPM URL on the OpenSIPS YUM repository website: http://yum.opensips.org/ by navigating to the "Repository RPMs" or "Packages" section and selecting your AlmaLinux version (e.g., EL8 or EL9 for AlmaLinux 8 or 9 respectively) and desired OpenSIPS version.

For example, to install the repository for OpenSIPS 3.4 on an AlmaLinux 9 (EL9 equivalent) system, the command would look something like this (always verify the exact URL from the OpenSIPS website):

Bash

# Replace with the correct URL for your AlmaLinux version and desired OpenSIPS version
# Example for OpenSIPS 3.4 on EL9 (x86_64):
sudo dnf install https://yum.opensips.org/3.4/releases/el/9/x86_64/opensips-yum-releases-3.4-6.el9.noarch.rpm -y
Note: The version number in the opensips-yum-releases package name (3.4-6.el9 in the example) might change. Please check the OpenSIPS YUM Repository for the most current URL for your AlmaLinux version (typically el/8/ or el/9/) and the OpenSIPS version you wish to install.

Once the OpenSIPS repository is added and your system repositories are up-to-date, you can install OpenSIPS:

Bash

sudo dnf install opensips -y
This command will install the OpenSIPS server and its core modules.

Install OpenSIPS CLI (Command Line Interface):
For OpenSIPS versions 3.x and newer, the opensipsctl tool has been replaced by opensips-cli. This should be installed as part of the opensips-yum-releases meta-package or can be installed separately if needed:

Bash

sudo dnf install opensips-cli -y


OpenSIPS often requires a database backend (like MySQL/MariaDB or PostgreSQL) for storing user data, dialog information, etc. You'll need to install the relevant OpenSIPS database module.

For MySQL/MariaDB:

Bash

sudo dnf install opensips-mysql -y
You will also need to have a MariaDB or MySQL server installed and configured.

Bash

sudo dnf install mariadb-server -y
sudo systemctl enable --now mariadb
sudo mysql_secure_installation # Follow prompts to secure MariaDB


Once configured, you can start the OpenSIPS service and enable it to start on boot:

Bash

sudo systemctl start opensips
sudo systemctl enable opensips



Verify OpenSIPS Status:

Bash

sudo systemctl status opensips
opensips-cli -x mi ps # Check running processes via MI interface





CONFIGURE and RUN

udo firewall-cmd --permanent --add-port=5060/udp
sudo firewall-cmd --permanent --add-port=5060/tcp
sudo firewall-cmd --permanent --add-port=5061/tcp # For TLS
sudo firewall-cmd --permanent --add-port=5061/udp # For DTLS if used
sudo firewall-cmd --reload

SELinux: If SELinux is enabled in enforcing mode, you might encounter permissions issues. You may need to configure SELinux policies accordingly or, for testing purposes only, temporarily set it to permissive mode (sudo setenforce 0). Consult OpenSIPS and SELinux documentation for proper configuration in an enforcing environment.

Define AUTH_REALM: Change #!define AUTH_REALM "opensips.example.com" at the top of the configuration

File Permissions: 
  Ensure OpenSIPS has read access to /usr/local/etc/opensips/auth_credentials.txt 
  and read/write access to /usr/local/etc/opensips/usrloc.txt


sudo mkdir -p /usr/local/etc/opensips
sudo touch /usr/local/etc/opensips/auth_credentials.txt
sudo touch /usr/local/etc/opensips/usrloc.txt
# Assuming OpenSIPS runs as 'opensips' user and 'opensips' group:
sudo chown opensips:opensips /usr/local/etc/opensips/auth_credentials.txt /usr/local/etc/opensips/usrloc.txt
sudo chmod 640 /usr/local/etc/opensips/auth_credentials.txt # Read for OpenSIPS
sudo chmod 660 /usr/local/etc/opensips/usrloc.txt      # Read/Write for OpenSIPS

Firewall (GCLOUD & Linux):

GCLOUD Firewall Rules:
Allow UDP and TCP traffic on port 5060 to your GCLOUD instance (34.21.27.147) from:
Twilio's signaling IP addresses (get these from Twilio documentation).
The IP address(es) of your test softphone if it's external.

Linux Firewall (on the OpenSIPS server, e.g., iptables or firewalld):
Ensure port 5060 (UDP/TCP) is open for incoming connections.
sudo apt install ufw (if not installed)
sudo ufw allow 5060/udp
sudo ufw allow 5060/tcp
sudo ufw enable
(More specific rules are better, e.g., sudo ufw allow from <TWILIO_IP> to any port 5060 proto udp)

Start/restart OpenSIPS: sudo systemctl restart opensips (or /etc/init.d/opensips restart).
Check logs: sudo journalctl -u opensips -f or tail -f /var/log/syslog | grep opensips (depending on your logging setup).

