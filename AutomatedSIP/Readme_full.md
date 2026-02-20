### How to Use the Script

1.  **Install Libraries:** You need to install the `aiosip` and `websockets` libraries.

    Bash

    ```
    pip install aiosip websockets

    ```

2.  **Prepare Your Directory Structure:** Create a directory structure exactly as specified. Your WAV files must be named numerically (`1.wav`, `2.wav`, etc.).

    ```
    /path/to/your/main_directory/
    ├── CallA/
    │   ├── 1.wav
    │   ├── 2.wav
    │   └── 3.wav
    └── CallB/
        ├── 1.wav
        ├── 2.wav
        └── 3.wav

    ```

    *Note: The script assumes your WAV files are in a format compatible with your SIP endpoint (e.g., 8kHz, 16-bit, mono PCM is standard).*

3.  **Run the Script:** Execute the script from your command line, providing all the required arguments.

    Bash

    ```
    python your_script_name.py\
      --to "sip:service@10.10.10.1"\
      --endpoint "10.10.10.1:5060"\
      --model "MyTestModel-v1.2"\
      --directory "/path/to/your/main_directory/"

    ```

### Key Features and Explanations

-   **Asynchronous Operations:** The entire script is built on `asyncio` to efficiently handle network I/O for two concurrent SIP calls and a WebSocket without blocking.
-   **Argument Parsing:** `argparse` is used for clean and clear command-line argument handling.
-   **SIP Call Handling:**
    -   The `aiosip.SipProtocol.dial` function initiates the calls.
    -   We pass the custom `ADDI-Model` header in the `headers` dictionary.
    -   The `ADDI-TRANSACTION-ID` is retrieved from the `200 OK` response headers of the first call.
    -   `dialog.send_dtmf()` is used to send the touch tones.
    -   `dialog.bye()` ensures the calls are terminated gracefully.
-   **RTP Audio Streaming:**
    -   The script uses `aiosip`'s built-in `dialog.play_audio()` method. This is a high-level function that simplifies the process immensely, as it handles opening the WAV file, reading the audio frames, and streaming them via RTP for you.
-   **WebSocket Interaction:**
    -   The `websockets` library connects to the endpoint using the transaction ID.
    -   `websocket.recv()` waits for a message to arrive from the server after each audio file is played.
-   **Structured Logic:** The main logic is encapsulated in the `DualCallApplication` class, making the code organized and easier to maintain.
-   **Robust Cleanup:** A `try...finally` block ensures that even if an error occurs, the script will attempt to write the results it has collected, close the WebSocket, and properly terminate the SIP calls.
-   **File Handling:** The results are saved in a neatly formatted JSON file named after the transaction ID, making it easy to correlate results with a specific run.