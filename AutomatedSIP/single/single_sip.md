# Instructions for ADDI SIP Client (Go Implementation)

This guide provides the necessary steps to build, configure, and run the Go-based SIP client for placing calls, streaming audio, and collecting ADDI translation responses.

---

## 1. Prerequisites and Installation

### System Requirements

- **Go 1.22 or newer:** Ensure you have Go installed. Check by running `go version` in your terminal.
- **Git:** Required for dependency management
- **Audio Tools:** Optional tools like Audacity for audio file preparation

### Step 1: Build the Application

Navigate to the AutomatedSIP directory and build the Go application:

```bash
cd AutomatedSIP/single
go build -o sip-client main.go
```

This will create an executable named `sip-client` in the current directory.

---

## 2. Audio File Preparation

### Audio Format Requirements (Strictly Enforced)

Your WAV files **must** meet these exact specifications:

- **Sample Rate:** 8000 Hz
- **Bit Depth:** 16-bit
- **Channels:** Mono (1 channel)
- **Format:** WAV

**The application will refuse to run if your audio file doesn't match these requirements.**

### Converting Audio Files

Use a free audio editor like Audacity to convert your audio files:

1. Open your audio file in Audacity
2. Go to **Tracks → Resample** and set to 8000 Hz
3. Go to **Tracks → Mix and Render** (if stereo) to convert to mono
4. Go to **File → Export → Export as WAV**
5. In the export dialog, ensure:
   - Sample Rate: 8000 Hz
   - Channels: Mono
   - Sample Format: 16-bit PCM

---

## 3. Usage

### Command Structure

```bash
./sip-client [OPTIONS]
```

### Required Parameters

All of the following parameters are required:

| Parameter       | Short | Description                               | Example                                |
| --------------- | ----- | ----------------------------------------- | -------------------------------------- |
| `--server`      | `-s`  | SIP server address with port              | `172.24.207.13:5060`                   |
| `--from`        | `-f`  | User identifier                           | `client`                               |
| `--to`          | `-t`  | Directory phone number                    | `+1234567890`                          |
| `--audio`       | `-a`  | Path to WAV audio file                    | `./wav/test.wav`                       |
| `--asr`         |       | ASR Engine UUID                           | `550e8400-e29b-41d4-a716-446655440000` |
| `--tts`         |       | TTS Engine UUID                           | `550e8400-e29b-41d4-a716-446655440001` |
| `--translation` |       | Translation Engine UUID                   | `550e8400-e29b-41d4-a716-446655440002` |
| `--websocket`   | `-w`  | WebSocket server address with port        | `172.24.207.13:9000`                   |
| `--trunk`       |       | SIP trunk identifier for ADDI_SPOOF_TRUNK | `550e8400-e29b-41d4-a716-446655440002` |

### Optional Parameters

| Parameter     | Short | Description                          | Default             |
| ------------- | ----- | ------------------------------------ | ------------------- |
| `--duration`  | `-d`  | Call duration in seconds             | Audio file duration |
| `--log-level` |       | Log Level (INFO, DEBUG, WARN, ERROR) | INFO                |

### Complete Example

```bash
./sip-client \
  --server "172.24.207.13:5060" \
  --from "client" \
  --to "+1234567890" \
  --audio "./wav/greeting.wav" \
  --asr "550e8400-e29b-41d4-a716-446655440000" \
  --tts "550e8400-e29b-41d4-a716-446655440001" \
  --translation "550e8400-e29b-41d4-a716-446655440002" \
  --websocket "172.24.207.13:9000" \
  --trunk "550e8400-e29b-41d4-a716-446655440003"
```

---

## 4. SIP Trunk Configuration

### ADDI_SPOOF_TRUNK Feature

The `--trunk` parameter specifies which SIP trunk the ADDI server should use for processing your call. This parameter must be provided for all calls.

**How it works:**

- The `--trunk` parameter is mandatory and must be provided
- The client sets the User-Agent header to `ADDI_SPOOF_TRUNK:{trunk-uuid}`
- The ADDI server reads this value to determine which SIP trunk configuration to use

**User-Agent header format:**

- Format: `"ADDI_SPOOF_TRUNK:550e8400-e29b-41d4-a716-446655440002"`
- The trunk identifier directly follows the colon without spaces

### Use Cases

- **Development Testing:** Force calls through specific test trunks
- **Multi-tenant Systems:** Route calls to tenant-specific trunks
- **Load Balancing:** Direct calls to specific trunk groups
- **Feature Testing:** Test trunk-specific features or configurations

---

## 5. Application Behavior

### Startup Process

1. **Parameter Validation:** All required parameters are checked
2. **Audio File Validation:** WAV file format is strictly validated
3. **Audio Conversion:** WAV is converted to PCMU (G.711 μ-law) format
4. **Duration Calculation:** If not specified, duration is calculated from audio file

### Call Process

1. **SIP INVITE:** Sends INVITE with ADDI-Model header containing engine UUIDs
2. **Media Setup:** Establishes RTP media session for audio streaming
3. **WebSocket Connection:** Connects to WebSocket server using ADDI-TRANSACTION-ID
4. **Audio Streaming:** Streams audio frames at 20ms intervals (160 samples per frame)
5. **Real-time Collection:** Streams WebSocket messages to NDJSON file as they arrive
6. **Graceful Termination:** Sends SIP BYE message to properly end the call

### Audio Streaming Behavior

- **Audio Playback:** Audio plays once at the beginning of the call
- **Silence Padding:** If call duration exceeds audio length, silence is streamed
- **Frame Timing:** Precise 20ms frame timing for optimal RTP streaming
- **Progress Logging:** Progress is logged every 5 seconds

---

## 5. Output and Results

### Console Output

The application provides detailed structured logging:

```

==============================================================
        ADDI Single-Leg SIP Client - Automated Test
==============================================================
 SIP Server        : 172.24.207.13:5060
 From              : mark
 To                : +1234567
 WebSocket Server  : 127.0.0.1:9000
 SIP Trunk         : 57c20d2d-084f-49a8-80ac-80d1f8ae5af8
 Audio File        : ./wav/pctshoot-en.wav
 Call Duration     : 0 seconds
 ASR Engine        : 6dde8ee2-b670-4465-9ef2-a9faf821a19c
 TTS Engine        : 25b8cd3b-af2b-4036-bdca-802f3dd867a5
 Translation Engine: c3b4517a-1911-4e2b-8a04-c72354377593
 Log Level         : info
==============================================================

05:18:26.000 | INFO  | Audio file loaded successfully bitDepth=16 channels=1 sampleRate=8000 samples=174783
05:18:26.000 | INFO  | Audio converted to PCMU format pcmuBytes=174783
05:18:26.000 | INFO  | Using audio file duration autoDuration=21
05:18:26.000 | INFO  | Media session created localAddr=172.24.207.13:40729
05:18:26.000 | INFO  | Starting INVITE from=mark localIP=172.24.207.13 rtpPort=40729 server=172.24.207.13:5060 to=+1234567
05:18:29.000 | INFO  | Call answered reason=OK statusCode=200
05:18:29.000 | INFO  | Media session established remoteAddr=172.24.207.13:42811
05:18:29.000 | INFO  | Using ADDI-TRANSACTION-ID from SIP response transactionID=508c56b4-f787-4ed8-bcc2-16344eb38ec8
05:18:29.000 | INFO  | Connecting to WebSocket wsURI=ws://127.0.0.1:9000/live/508c56b4-f787-4ed8-bcc2-16344eb38ec8/ws
05:18:29.000 | INFO  | WebSocket connection established
05:18:29.000 | INFO  | Starting audio stream duration=21
05:18:29.000 | INFO  | Audio streaming in progress..
05:18:29.000 | INFO  | Please ENTER to hang up early or wait for completion
05:18:29.000 | INFO  | Starting WebSocket streaming and collection
05:18:29.000 | INFO  | Starting RTP stream audioDurationSec=21 frameSize=160 totalFrames=1092
05:18:29.000 | INFO  | NDJSON stream collection started filename=508c56b4-f787-4ed8-bcc2-16344eb38ec8.ndjson
05:18:31.000 | INFO  | WebSocket message written to NDJSON stream msgLength=160 sequence=1
05:18:34.000 | INFO  | Audio streaming progress elapsed=5.001329036 frame=250 remaining=15
05:18:39.000 | INFO  | Audio streaming progress elapsed=10.001241402 frame=500 remaining=10
05:18:44.000 | INFO  | Audio streaming progress elapsed=15.002221101 frame=750 remaining=5
05:18:45.000 | INFO  | WebSocket message written to NDJSON stream msgLength=548 sequence=2
05:18:48.000 | INFO  | WebSocket message written to NDJSON stream msgLength=360 sequence=3
05:18:49.000 | INFO  | Audio streaming progress elapsed=20.00044481 frame=1000 remaining=0
05:18:50.000 | INFO  | Audio streaming completed duration=21.001062624 totalFramesSent=1049
05:18:50.000 | INFO  | Audio streaming completed
05:18:50.000 | INFO  | Sending BYE to terminate call
05:18:50.000 | INFO  | BYE sent successfully
05:18:50.000 | INFO  | Waiting for WebSocket collection to finish...
05:18:51.000 | INFO  | WebSocket closed by server (expected after BYE)
05:18:51.000 | INFO  | WebSocket message channel closed
05:18:51.000 | INFO  | Successfully completed NDJSON stream collection filename=508c56b4-f787-4ed8-bcc2-16344eb38ec8.ndjson messageCount=3 transactionID=508c56b4-f787-4ed8-bcc2-16344eb38ec8
05:18:51.000 | INFO  | WebSocket collection completed
05:18:51.000 | INFO  | Media session closed
05:18:51.000 | INFO  | Call completed successfully

```

### Generated Files

During the call, an NDJSON (Newline Delimited JSON) file is created and streamed in real-time with the transaction ID as the filename:

**Example: `<transaction-id>.ndjson`**

Each line in the NDJSON file represents a single WebSocket message with complete call context:

```json
{"call_metadata":{"transaction_id":"508c56b4-f787-4ed8-bcc2-16344eb38ec8","start_time":"2025-06-26T21:18:29Z","local_ip":"172.24.207.13"},"call_parameters":{"sip_server":"172.24.207.13:5060","from":"mark","to":"+1234567","audio_file":"./wav/pctshoot-en.wav","duration":21,"asr_engine":"6dde8ee2-b670-4465-9ef2-a9faf821a19c","tts_engine":"25b8cd3b-af2b-4036-bdca-802f3dd867a5","translation_engine":"c3b4517a-1911-4e2b-8a04-c72354377593","ws_server":"127.0.0.1:9000","sip_trunk":"57c20d2d-084f-49a8-80ac-80d1f8ae5af8"},"message":"{\n  \"participant\": \"mark\",\n  \"timestamp\": \"2025-06-26T21:18:31.693613321Z\",\n  \"text\": \"Hi.\",\n  \"translated\": \"Hola.\",\n  \"source\": \"ES-ES\",\n  \"target\": \"EN-US\"\n}","parsed_message":{"participant":"mark","source":"ES-ES","target":"EN-US","text":"Hi.","timestamp":"2025-06-26T21:18:31.693613321Z","translated":"Hola."},"sequence":1,"timestamp":"2025-06-26T21:18:31Z","transaction_id":"508c56b4-f787-4ed8-bcc2-16344eb38ec8","type":"websocket_message"}
{"call_metadata":{"transaction_id":"508c56b4-f787-4ed8-bcc2-16344eb38ec8","start_time":"2025-06-26T21:18:29Z","local_ip":"172.24.207.13"},"call_parameters":{"sip_server":"172.24.207.13:5060","from":"mark","to":"+1234567","audio_file":"./wav/pctshoot-en.wav","duration":21,"asr_engine":"6dde8ee2-b670-4465-9ef2-a9faf821a19c","tts_engine":"25b8cd3b-af2b-4036-bdca-802f3dd867a5","translation_engine":"c3b4517a-1911-4e2b-8a04-c72354377593","ws_server":"127.0.0.1:9000","sip_trunk":"57c20d2d-084f-49a8-80ac-80d1f8ae5af8"},"message":"{\n  \"participant\": \"mark\",\n  \"timestamp\": \"2025-06-26T21:18:45.288139162Z\",\n  \"text\": \"I'm calling because my computer keeps freezing up. It started yes yesterday, and now I can't get any work done. Every time I try to open a program, the whole screen just locks up, and I have to restart it.\",\n  \"translated\": \"Te llamo porque mi ordenador se congela. Empezó sí ayer, y ahora no puedo hacer ningún trabajo. Cada vez que intento abrir un programa, toda la pantalla se bloquea y tengo que reiniciarlo.\",\n  \"source\": \"ES-ES\",\n  \"target\": \"EN-US\"\n}","parsed_message":{"participant":"mark","source":"ES-ES","target":"EN-US","text":"I'm calling because my computer keeps freezing up. It started yes yesterday, and now I can't get any work done. Every time I try to open a program, the whole screen just locks up, and I have to restart it.","timestamp":"2025-06-26T21:18:45.288139162Z","translated":"Te llamo porque mi ordenador se congela. Empezó sí ayer, y ahora no puedo hacer ningún trabajo. Cada vez que intento abrir un programa, toda la pantalla se bloquea y tengo que reiniciarlo."},"sequence":2,"timestamp":"2025-06-26T21:18:45Z","transaction_id":"508c56b4-f787-4ed8-bcc2-16344eb38ec8","type":"websocket_message"}
{"call_metadata":{"transaction_id":"508c56b4-f787-4ed8-bcc2-16344eb38ec8","start_time":"2025-06-26T21:18:29Z","local_ip":"172.24.207.13"},"call_parameters":{"sip_server":"172.24.207.13:5060","from":"mark","to":"+1234567","audio_file":"./wav/pctshoot-en.wav","duration":21,"asr_engine":"6dde8ee2-b670-4465-9ef2-a9faf821a19c","tts_engine":"25b8cd3b-af2b-4036-bdca-802f3dd867a5","translation_engine":"c3b4517a-1911-4e2b-8a04-c72354377593","ws_server":"127.0.0.1:9000","sip_trunk":"57c20d2d-084f-49a8-80ac-80d1f8ae5af8"},"message":"{\n  \"participant\": \"mark\",\n  \"timestamp\": \"2025-06-26T21:18:48.89885334Z\",\n  \"text\": \"I've already tried restarting it three times today, but it keeps happening. Help me figure out what's wrong?\",\n  \"translated\": \"Ya he intentado reiniciarlo tres veces hoy, pero sigue sucediendo. ¿Me ayudas a averiguar qué pasa?\",\n  \"source\": \"ES-ES\",\n  \"target\": \"EN-US\"\n}","parsed_message":{"participant":"mark","source":"ES-ES","target":"EN-US","text":"I've already tried restarting it three times today, but it keeps happening. Help me figure out what's wrong?","timestamp":"2025-06-26T21:18:48.89885334Z","translated":"Ya he intentado reiniciarlo tres veces hoy, pero sigue sucediendo. ¿Me ayudas a averiguar qué pasa?"},"sequence":3,"timestamp":"2025-06-26T21:18:48Z","transaction_id":"508c56b4-f787-4ed8-bcc2-16344eb38ec8","type":"websocket_message"}

```

#### NDJSON Structure

Each line contains:

- **`type`**: Always "websocket_message"
- **`timestamp`**: When the message was received
- **`transaction_id`**: Unique call identifier
- **`message`**: Raw WebSocket message content
- **`parsed_message`**: Parsed JSON structure (when applicable)
- **`sequence`**: Message sequence number
- **`call_parameters`**: Complete call configuration
- **`call_metadata`**: Call session metadata

---

## 6. Interactive Controls

### During Call Execution

- **Press ENTER:** Hang up the call early
- **Press Ctrl+C:** Graceful shutdown with proper SIP BYE message
- **Wait:** Let the call complete naturally based on duration

### Graceful Shutdown

The application handles shutdown signals properly:

1. Sends SIP BYE message to terminate the call
2. Closes WebSocket connections
3. Saves collected data to JSON file
4. Cleans up all resources

---

## 7. Troubleshooting

### Common Issues

**Audio File Rejected:**

```
{"level":"fatal","error":"unsupported sample rate 44100 Hz, only 8000Hz supported"}
```

_Solution:_ Convert your audio file to 8000 Hz, 16-bit, mono WAV format.

**SIP Server Connection Failed:**

```
{"level":"fatal","error":"INVITE failed: connection refused"}
```

_Solution:_ Verify the SIP server address and port. Ensure the server is running.

**WebSocket Connection Failed:**

```
{"level":"warn","message":"Failed to connect to WebSocket - continuing without live monitoring"}
```

_Solution:_ Verify the WebSocket server address. The call will continue without real-time monitoring.

**Call Not Answered:**

```
{"level":"fatal","error":"call not answered: timeout"}
```

_Solution:_ Verify the destination number is correct and reachable.

### Debug Mode

For verbose logging, you can redirect output to a file:

```bash
./sip-client [options] 2>&1 | tee call-debug.log
```

### Network Issues

- Ensure SIP ports (typically 5060) are not blocked by firewalls
- Verify RTP port range is accessible for media streaming
- Check that the local IP address is correctly detected

---

## 8. Getting Help

### Command Help

```bash
./sip-client --help
```

### Support

For issues related to:

- **ADDI Server Integration:** Check server logs for ADDI-TRANSACTION-ID correlation
- **Audio Issues:** Verify audio file format with tools like `ffprobe`
- **Network Issues:** Use network debugging tools like `tcpdump` or `wireshark`
