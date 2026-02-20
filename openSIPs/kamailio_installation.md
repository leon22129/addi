# Kamailio Install in Almalinux

## System Preparation

### Update System and Set SELinux to Permissive Mode

```bash
sudo dnf update
sudo setenforce 0
sudo sed -i 's/^SELINUX=.*/SELINUX=permissive/g' /etc/selinux/config
sestatus # check the status
```

## Add the Kamailio YUM Repository

```bash
sudo yum -y install dnf-plugins-core
sudo yum config-manager --add-repo https://rpm.kamailio.org/centos/kamailio.repo
sudo dnf -y repolist
```

## Install Kamailio SIP Server and MariaDB

### Install MariaDB Server

```bash
sudo dnf -y install mariadb-server
sudo systemctl enable --now mariadb
sudo mysql_secure_installation
```
Note: If `mariadb-server` installation shows error, try install it with `--allowerasing`

### Test database connection:
```bash
mysql -u root -p
```

You can change the admin password of root by running this command for the first time.

### Install Kamailio and Required Modules

```bash
sudo yum install -y \
  nano kamailio kamailio-mysql kamailio-presence kamailio-ldap \
  kamailio-debuginfo kamailio-xmpp kamailio-unixodbc kamailio-utils \
  kamailio-gzcompress kamailio-tls kamailio-outbound
```

Check Kamailio version:

```bash
kamailio -version
```


## Configure Kamailio Database

### Edit Kamailio Configuration File

```bash
sudo nano /etc/kamailio/kamctlrc
```

Set the following values:

```bash
DBENGINE=MYSQL
DBHOST=localhost
```

### Create Kamailio Database and Tables

```bash
$ sudo kamdbctl create -y
```

**Here are default users created:**

* `kamailio`: read/write access (password: `kamailiorw`)
* `kamailioro`: read-only access (password: `kamailioro`)

<br>
<br>

# Configuration and Run

## Kamailio Configuration Files

Edit the following three files.
### Main Configuration File

```bash
sudo nano /etc/kamailio/kamailio.cfg
```

Replace content from:
[kamailio.cfg](https://github.com/TTEC-Engage-Digital/addi/blob/qa-mvp1.3/openSIPs/kamailio.cfg)

### Dispatcher List

```bash
sudo nano /etc/kamailio/dispatcher.list
```

Replace content from:
[dispatcher.list](https://github.com/TTEC-Engage-Digital/addi/blob/qa-mvp1.3/openSIPs/dispatcher.list)

### Dispatcher Management Script

```bash
sudo nano /etc/kamailio/dispatcher_manage.sh
```

Replace content from:
[dispatcher_manage.cfg](https://github.com/TTEC-Engage-Digital/addi/blob/qa-mvp1.3/openSIPs/dispatcher_manage.sh)

---

## Kamailio Service Restart

Everytime there is a change to the above configuration files, restart service using:
```bash
sudo systemctl restart kamailio
```

Check the status of service using:
```bash
sudo systemctl status kamailio
```

If the service is not running, troubleshot using one of these commands
```bash
sudo journalctl -xeu kamailio.service
sudo kamailio -c
```
---
[Here](https://computingforgeeks.com/how-to-install-kamailio-sip-server-on-rocky-almalinux/) is additional info of the installation.