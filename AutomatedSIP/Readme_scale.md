SIPp B2BUA Performance Testing Toolkit
======================================

This toolkit is designed to help you load and performance test your SIP-based B2BUA (Back-to-Back User Agent) application. It uses SIPp to simulate a high volume of calls, providing the flexibility to control call rates, duration, and concurrency.

Key Features:
-------------

-   **Realistic Call Scenarios:** Simulates a complete call flow, including an initial call to your application and a callback from your application.

-   **Dynamic Transaction IDs:** Generates a unique `ADDI-TRANSACTION-ID` for each call, allowing for precise tracking and correlation.

-   **Configurable Callbacks:** Specifies a dynamic callback URI using the `ADDI-CALLBACK` header, enabling your application to route calls back to the correct SIPp instance.

-   **Flexible Test Parameters:** Control the test execution through command-line arguments, including:

    -   Call duration

    -   Total number of calls

    -   Maximum concurrent calls

    -   Call rate (calls per second)

-   **Comprehensive Logging:** Leverages SIPp's built-in logging capabilities to capture detailed information about each call.

Files Included:
---------------

-   **`README.md`**: This file, providing an overview and instructions.

-   **`b2bua_caller.xml`**: The SIPp XML scenario for initiating the call to your application.

-   **`b2bua_callee.xml`**: The SIPp XML scenario for receiving the callback from your application.

-   **`run_test.sh`**: A shell script to automate the execution of the SIPp tests.

-   **`sipp_us_big.wav`**: A sample WAV file for use in the test calls.

YOU NEED TO CREATE THE WAV FILE - most likely 8 bit u-law 60 seconds would work or longer.  Can build from a TTS Enbgine


Prerequisites:
--------------

1.  **SIPp:** You must have SIPp installed on your system. You can download it from the official [SIPp website](https://sipp.sourceforge.net/ "null").

2.  **Shell Environment:** A Unix-like shell environment (like Bash) is required to run the `run_test.sh` script.

How to Use:
-----------

1.  **Review the Configuration:** Open the `run_test.sh` script and review the default a nd user-provided variables. You can either pass these in as command line arguments or you can hardcode them.

2.  **Execute the Test:** Run the `run_test.sh` script from your terminal, providing the necessary arguments.

    ```
    ./run_test.sh -d <call_duration> -n <total_calls> -c <max_concurrent_calls> -r <call_rate> -p <wav_file_path> -t <to_phone_number> -e <sip_endpoint>

    ```

    For example:

    ```
    ./run_test.sh -d 60 -n 100 -c 10 -r 5 -p ./sipp_us_big.wav -t 18005551212 -e 192.168.1.100:5060

    ```

3.  **Monitor the Output:** SIPp will display real-time statistics in your terminal. You can also review the generated log files for more detailed information.

Scenario Descriptions:
----------------------

### `b2bua_caller.xml`

This scenario initiates the call to your B2BUA application. It sends an `INVITE` request with the following custom headers:

-   `ADDI-TRANSACTION-ID`: A unique GUID for the transaction.

-   `ADDI-CALLBACK`: The SIP URI for your application to call back to.

Once the call is established, it will play the specified WAV file.

### `b2bua_callee.xml`

This scenario listens for the callback from your B2BUA application. It expects the `ADDI-TRANSACTION-ID` to be present in the SIP URI of the `INVITE` request. This allows for proper correlation with the initial outbound call. Once the call is established, it will play the specified WAV file.

Customization:
--------------

You can customize the SIPp XML scenarios to match the specific requirements of your application. For example, you may need to modify the authentication credentials, add or remove headers, or change the call flow.

Feel free to extend the `run_test.sh` script to incorporate additional logic or to integrate with your existing testing frameworks.