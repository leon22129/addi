#!/bin/bash

# Dispatcher List Management Script for Kamailio
# Automatically updates dispatcher.list for dynamic SIP Translation Servers

# --- Configuration ---
# Make sure this path matches the DISPATCHER_LIST define in kamailio.cfg
DISPATCHER_FILE="/etc/kamailio/dbtext/dispatcher"
# Log file for script actions
LOG_FILE="/etc/kamailio/dispatcher_manage.log"
# Kamailio control utility path (adjust if needed)
KAMCTL_CMD="/usr/sbin/kamctl" # Or /usr/local/sbin/kamctl etc.
# Dispatcher group ID for STS servers (must match define in kamailio.cfg)
STS_GROUP_ID=1
# Default weight/priority (optional, can be added to dispatcher line)
DEFAULT_FLAGS=3 # 1 = Active, no probing needed as registration handles presence

DOLOGGING="false"

# --- Functions ---

function log_message() {
  if [[ "$DOLOGGING"  == "true" ]]; then
    # Ensure log directory exists
    local log_dir=$(dirname "$LOG_FILE")
    if [ ! -d "$log_dir" ]; then
        mkdir -p "$log_dir"
        # Set permissions appropriately if needed, e.g., chown kamailio:kamailio "$log_dir"
    fi
    echo "[$(date +'%Y-%m-%d %H:%M:%S')] $1" >> "$LOG_FILE"
  fi
}

function reload_dispatcher() {
    log_message "Reloading Kamailio dispatcher..."
    # Use kamctl to reload the dispatcher module's list from the file
    if $KAMCTL_CMD dispatcher reload > /dev/null 2>&1; then
        log_message "Kamailio dispatcher reloaded successfully."
    else
        log_message "ERROR: Failed to reload Kamailio dispatcher. Check kamctl permissions and Kamailio status."
    fi
}

function add_to_dispatcher() {
    local uri=$1
    # Basic validation: check if URI starts with sip:
    if [[ ! "$uri" =~ ^sip: ]]; then
        log_message "ERROR: Invalid SIP URI format for add: $uri"
        exit 1
    fi

    # Check if URI already exists in the file for the specific group
    # Use grep with word boundaries (-w) for group ID and check for the URI
    if ! bash -c "$KAMCTL_CMD dispatcher show" | grep -q "$uri"; then
            cmdline=" dispatcher addgw ${STS_GROUP_ID} ${uri} ${DEFAULT_FLAGS} 0 ' ' 'ADDI_Server'"
        log_message "${cmdline}"
        stderr_file=$(mktemp)
        trap 'rm -f "$stderr_file"' EXIT

        eval "$KAMCTL_CMD $cmdline" 2> "$stderr_file"
        status=$?

        if [ $status -eq 0 ]; then
                log_message "Added SIP Translation Server: ${uri} to group ${STS_GROUP_ID}"
                reload_dispatcher
        else
                log_message "Eroor attempting to add STS to dispatcher table ${uri} group ${STS_GROUP_ID}. No changes made."
                if [ -s "$stderr_file" ]; then
                        cat "$stderr_file" > /etc/kamailio/lasterr
                fi
                reload_dispatcher
        fi
    else
        log_message "SIP Translation Server ${uri} already exists in group ${STS_GROUP_ID}. No changes made."
        reload_dispatcher
    fi

#    if ! grep -q -w "^${STS_GROUP_ID}\s.*\s${uri}\s" "$DISPATCHER_FILE"; then
#        # Format: group_id set_id destination_uri flags [priority [attrs]]
#        # set_id is often 0 or same as group_id
#        echo "${STS_GROUP_ID} ${uri} ${DEFAULT_FLAGS}" >> "$DISPATCHER_FILE"
#        log_message "Added SIP Translation Server: ${uri} to group ${STS_GROUP_ID}"
#        reload_dispatcher
#    else
#        log_message "SIP Translation Server ${uri} already exists in group ${STS_GROUP_ID}. No changes made."
#        # Optionally, could update flags/timestamp here if needed
#    fi
}

function remove_from_dispatcher() {
    local uri=$1
     # Basic validation: check if URI starts with sip:
    if [[ ! "$uri" =~ ^sip: ]]; then
        log_message "ERROR: Invalid SIP URI format for remove: $uri"
        exit 1
    fi

    # Check if URI exists before trying to remove
    if grep -q -w "^${STS_GROUP_ID}\s.*\s${uri}\s" "$DISPATCHER_FILE"; then
        # Remove the line containing the specific URI within the STS group
        # Use sed: Match start of line (^), group ID (\s for space), anything (.*), the URI (\s), anything ($)
        sed -i "/^${STS_GROUP_ID}\s.*\s${uri}\s.*$/d" "$DISPATCHER_FILE"
        log_message "Removed SIP Translation Server: ${uri} from group ${STS_GROUP_ID}"
        reload_dispatcher
    else
        log_message "SIP Translation Server ${uri} not found in group ${STS_GROUP_ID}. No changes made."
    fi
}

# --- Main Script Logic ---

# Check arguments
if [ "$#" -ne 2 ]; then
    log_message "ERROR: Usage: $0 <add|remove> <sip_uri>"
    exit 1
fi

ACTION=$1
SIP_URI=$2

log_message "Script called with action: $ACTION, URI: $SIP_URI"

# Ensure dispatcher file exists
if [ ! -f "$DISPATCHER_FILE" ]; then
    log_message "WARN: Dispatcher file $DISPATCHER_FILE not found. Creating empty file."
    touch "$DISPATCHER_FILE"
    # Set permissions appropriately if needed, e.g., chown kamailio:kamailio "$DISPATCHER_FILE"
fi

case "$ACTION" in
    add)
        add_to_dispatcher "$SIP_URI"
        ;;
    remove)
        remove_from_dispatcher "$SIP_URI"
        ;;
    *)
        log_message "ERROR: Invalid action '$ACTION'. Use 'add' or 'remove'."
        exit 1
        ;;
esac

exit 0
