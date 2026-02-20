#!/bin/bash

# Default values
CALL_DURATION=30
TOTAL_CALLS=10
MAX_CONCURRENT=5
CALL_RATE=2
WAV_FILE="sipp_us_big.wav"
TO_PHONE=""
SIP_ENDPOINT=""

# Function to display usage
usage() {
    echo "Usage: $0 -d <call_duration> -n <total_calls> -c <max_concurrent_calls> -r <call_rate> -p <wav_file_path> -t <to_phone_number> -e <sip_endpoint>"
    exit 1
}

# Parse command-line arguments
while getopts ":d:n:c:r:p:t:e:" opt; do
    case ${opt} in
        d) CALL_DURATION=$OPTARG;;
        n) TOTAL_CALLS=$OPTARG;;
        c) MAX_CONCURRENT=$OPTARG;;
        r) CALL_RATE=$OPTARG;;
        p) WAV_FILE=$OPTARG;;
        t) TO_PHONE=$OPTARG;;
        e) SIP_ENDPOINT=$OPTARG;;
        \?) echo "Invalid option: -$OPTARG" >&2; usage;;
        :) echo "Option -$OPTARG requires an argument." >&2; usage;;
    esac
done

# Check for mandatory arguments
if [ -z "$TO_PHONE" ] || [ -z "$SIP_ENDPOINT" ]; then
    echo "Error: Missing mandatory arguments -t (to phone number) and -e (SIP endpoint)."
    usage
fi

# Function to generate a GUID
generate_guid() {
    if command -v uuidgen &> /dev/null; then
        uuidgen
    elif command -v cf-uuid &> /dev/null; then
        cf-uuid
    else
        cat /proc/sys/kernel/random/uuid
    fi
}

# Generate a unique transaction ID for this test run
TRANSACTION_ID=$(generate_guid)

# Start the callee (listening for the callback)
sipp -sf b2bua_callee.xml -p 8836 -i 127.0.0.1 -m 1 &
CALLEE_PID=$!

# Give the callee a moment to start up
sleep 2

# Start the caller
sipp -sf b2bua_caller.xml "$SIP_ENDPOINT" \
    -s "$TO_PHONE" \
    -d "$CALL_DURATION"000 \
    -l "$MAX_CONCURRENT" \
    -m "$TOTAL_CALLS" \
    -r "$CALL_RATE" \
    -i 127.0.0.1 -p 8835 \
    -inf <(echo "$TRANSACTION_ID,$CALL_DURATION") \
    -bg

# Wait for the caller to finish
wait $!

# Kill the callee
kill $CALLEE_PID

echo "Test run complete."
