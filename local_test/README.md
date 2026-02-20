# SIP INVITE Test Client

A simple Go application to send a SIP INVITE request using the `sipgo` library.

## Prerequisites

[sipgo](https://github.com/emiago/sipgo) library

## Configuration

Edit the constants in `main.go` to match your environment:

- `ADDRESS`: The SIP address to connect to.
- `TO`: The SIP address to send the INVITE request to.
- `CALLID`: The Call-Id for the INVITE request.
- `CSEQ`: The CSeq for the INVITE request.

### Example

```bash
ADDRESS = "sip:192.168.0.1:5060"
TO = "sip:microsoft_test@sipserver.com"
CALLID = "KDGpDCUIXP"
CSEQ = "1 INVITE"
```

## Running the application

```bash
go run main.go
```
