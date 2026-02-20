import asyncio
import argparse
import logging
import os
import json
import wave
from pathlib import Path

# Third-party libraries required:
# pip install aiosip websockets
import aiosip
import websockets

# Configure basic logging to see the script's progress and potential issues.
logging.basicConfig(level=logging.INFO)
LOG = logging.getLogger(__name__)

class DualCallApplication:
    """
    Handles the logic for creating two SIP calls, playing audio,
    and interacting with a WebSocket for transcriptions.
    """

    def __init__(self, to_uri, endpoint, model, directory):
        self._to_uri = to_uri
        self._endpoint_ip, self._endpoint_port = self._parse_endpoint(endpoint)
        self._model = model
        self._directory = Path(directory)
        self._sip_protocol = None
        self._transaction_id = None
        self._json_responses = []

    def _parse_endpoint(self, endpoint):
        """Parses the endpoint string into IP and port."""
        try:
            ip, port_str = endpoint.split(':')
            return ip, int(port_str)
        except ValueError:
            # Default to 5060 if port is not specified
            return endpoint, 5060

    async def run(self):
        """Main execution function to orchestrate the entire process."""
        LOG.info("Starting SIP and WebSocket automation script.")

        # Create a dialplan and SIP protocol handler
        dialplan = aiosip.Dialplan(handler=self._handle_call)
        self._sip_protocol = await aiosip.SipProtocol.create(
            dialplan=dialplan
        )

        call_a = None
        call_b = None
        websocket = None

        try:
            # --- Make the first call (Call A) ---
            LOG.info(f"Placing first call to {self._to_uri} via {self._endpoint_ip}:{self._endpoint_port}")
            call_a = await self._sip_protocol.dial(
                to_uri=self._to_uri,
                from_uri=f"sip:script-user@{self._endpoint_ip}",
                contact_uri=f"sip:script-user@{self._endpoint_ip}",
                remote_addr=(self._endpoint_ip, self._endpoint_port),
                headers={'ADDI-Model': self._model}
            )
            LOG.info("Call A connected (200 OK received).")

            # --- Extract Transaction ID and send DTMF on Call A ---
            self._transaction_id = call_a.response.headers.get('ADDI-TRANSACTION-ID')
            if not self._transaction_id:
                raise ValueError("Could not find 'ADDI-TRANSACTION-ID' header in the response for Call A.")
            LOG.info(f"Extracted ADDI-TRANSACTION-ID: {self._transaction_id}")

            await asyncio.sleep(2)
            LOG.info("Sending DTMF '12345#' to Call A.")
            call_a.send_dtmf("12345#")

            # --- Make the second call (Call B) ---
            LOG.info(f"Placing second call to {self._to_uri} via {self._endpoint_ip}:{self._endpoint_port}")
            call_b = await self._sip_protocol.dial(
                to_uri=self._to_uri,
                from_uri=f"sip:script-user-b@{self._endpoint_ip}",
                contact_uri=f"sip:script-user-b@{self._endpoint_ip}",
                remote_addr=(self._endpoint_ip, self._endpoint_port),
                headers={'ADDI-Model': self._model}
            )
            LOG.info("Call B connected (200 OK received).")

            # --- Send DTMF on Call B ---
            await asyncio.sleep(2)
            LOG.info("Sending DTMF '12345#' to Call B.")
            call_b.send_dtmf("12345#")

            # --- Establish WebSocket Connection ---
            ws_uri = f"ws://{self._endpoint_ip}:8080/live/{self._transaction_id}/ws" # Assuming port 8080 for websocket
            LOG.info(f"Connecting to WebSocket: {ws_uri}")
            websocket = await websockets.connect(ws_uri)
            LOG.info("WebSocket connection established.")

            # --- Main Interaction Loop ---
            await self._interaction_loop(call_a, call_b, websocket)

        except Exception as e:
            LOG.error(f"An error occurred: {e}", exc_info=True)
        finally:
            # --- Cleanup ---
            LOG.info("Starting cleanup process.")
            if self._json_responses:
                self._write_results_to_disk()

            if websocket:
                LOG.info("Closing WebSocket connection.")
                await websocket.close()

            if call_a:
                LOG.info("Ending Call A.")
                call_a.bye()
            if call_b:
                LOG.info("Ending Call B.")
                call_b.bye()

            if self._sip_protocol:
                LOG.info("Closing SIP protocol.")
                self._sip_protocol.close()

            LOG.info("Script finished.")

    async def _interaction_loop(self, call_a, call_b, websocket):
        """
        Loops through WAV files, playing them on alternating calls and
        collecting JSON responses.
        """
        counter = 1
        call_a_dir = self._directory / 'CallA'
        call_b_dir = self._directory / 'CallB'

        while True:
            wav_path_a = call_a_dir / f"{counter}.wav"
            if not wav_path_a.exists():
                LOG.info(f"No more WAV files found in {call_a_dir}. Ending loop.")
                break

            # --- Process Call A ---
            LOG.info(f"Processing {wav_path_a}")
            await self._play_audio_and_get_response(call_a, websocket, wav_path_a, f"CallA_{counter}")

            # --- Process Call B ---
            wav_path_b = call_b_dir / f"{counter}.wav"
            if wav_path_b.exists():
                LOG.info(f"Processing {wav_path_b}")
                await self._play_audio_and_get_response(call_b, websocket, wav_path_b, f"CallB_{counter}")
            else:
                LOG.warning(f"Corresponding file {wav_path_b} not found for counter {counter}. Skipping Call B turn.")

            counter += 1

    async def _play_audio_and_get_response(self, call, websocket, wav_path, call_label):
        """Plays a single audio file and waits for a single WebSocket message."""
        try:
            # aiosip's play_audio handles reading and streaming the file over RTP
            LOG.info(f"Playing {wav_path} on {call_label}.")
            await call.play_audio(str(wav_path))
            LOG.info(f"Finished playing {wav_path}. Waiting for JSON response...")

            # Wait for the corresponding transcription
            response_str = await websocket.recv()
            LOG.info(f"Received from WebSocket for {call_label}: {response_str}")

            response_json = json.loads(response_str)
            self._json_responses.append({
                "source_call": call_label,
                "source_file": str(wav_path),
                "response": response_json
            })

        except wave.Error as e:
            LOG.error(f"Error processing WAV file {wav_path}: {e}. Skipping.")
        except Exception as e:
            LOG.error(f"An error occurred during play/receive for {call_label}: {e}")
            # Depending on desired behavior, you might want to re-raise or break here
            raise

    def _write_results_to_disk(self):
        """Writes the collected JSON responses to a file."""
        output_filename = f"{self._transaction_id}.json"
        LOG.info(f"Writing {len(self._json_responses)} JSON responses to {output_filename}")
        try:
            with open(output_filename, 'w') as f:
                json.dump(self._json_responses, f, indent=4)
            LOG.info("Successfully wrote JSON results to disk.")
        except IOError as e:
            LOG.error(f"Failed to write results to disk: {e}")

    async def _handle_call(self, call, from_uri, to_uri):
        """Dummy handler for the dialplan, not used for outgoing calls."""
        LOG.info(f"Incoming call received (and ignored): {from_uri} -> {to_uri}")
        call.hangup()


def main():
    parser = argparse.ArgumentParser(
        description="SIP Call and WebSocket Automation Script.",
        formatter_class=argparse.RawTextHelpFormatter
    )
    parser.add_argument(
        '--to', required=True, dest='to_uri',
        help="The full SIP URI to call (e.g., sip:test@192.168.1.100)."
    )
    parser.add_argument(
        '--endpoint', required=True, dest='endpoint',
        help="The IP address and port of the SIP endpoint (e.g., 192.168.1.100:5060)."
    )
    parser.add_argument(
        '--model', required=True, dest='model',
        help="The value for the custom 'ADDI-Model' header."
    )
    parser.add_argument(
        '--directory', required=True, dest='directory',
        help="The path to the directory containing 'CallA' and 'CallB' subdirectories with WAV files."
    )

    args = parser.parse_args()

    # Validate directory
    call_a_dir = Path(args.directory) / 'CallA'
    call_b_dir = Path(args.directory) / 'CallB'
    if not call_a_dir.is_dir() or not call_b_dir.is_dir():
        print(f"Error: The specified directory '{args.directory}' must contain 'CallA' and 'CallB' subdirectories.")
        exit(1)

    app = DualCallApplication(
        to_uri=args.to_uri,
        endpoint=args.endpoint,
        model=args.model,
        directory=args.directory
    )

    try:
        asyncio.run(app.run())
    except KeyboardInterrupt:
        LOG.info("Script interrupted by user.")


if __name__ == "__main__":
    main()

