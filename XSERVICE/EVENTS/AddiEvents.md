Explanation:

Event Struct:
Timestamp: Records when the event occurred (set automatically).

Fields: A map[string]interface{} to hold the dynamic key-value pairs (like TYPE, MODE, VENDOR, Seconds, etc.). interface{} allows storing values of different types (string, int, bool, float).

Message: An optional descriptive string for the event.

JSON tags (json:"…") define how each field should be named when marshaling to JSON. omitempty means the field won’t appear in the JSON if its value is empty/zero.

BillingRecord Struct:
Holds the static data for the entire transaction.

TransactionID, TransactionStartTimeUTC, TransactionCloseTimeUTC: Store the core transaction details. CloseTime is a pointer (*time.Time) so it can be nil until explicitly set via the Close() method.

Events: A slice ([]Event) to hold all events for this transaction.

gorm:"-": This tag tells GORM to ignore this field when creating database table columns. You’d typically handle persistence of the events separately, perhaps by marshaling them into a JSONB column (see commented-out EventsJSON field as an example) or storing them in a related database table.

json:“events”: Includes the event list under the key “events” in the JSON output for the whole record (though the primary Json() method in EventManager returns only the list).

GORM tags (gorm:"…") are included as requested, suggesting how this struct could map to a database table (primaryKey, index).

EventManager Struct:
record: A pointer to the BillingRecord being managed.

mu: A sync.Mutex to ensure that adding events or accessing the Events slice is thread-safe if the EventManager is used concurrently by multiple goroutines.

EventBuilder Struct:
Used for the fluent API (New().Str(…).Int(…).Add()).

manager: A pointer back to the parent EventManager so Add() knows where to append the event.

event: A pointer to the Event struct currently being configured.

Methods:
Create, CreateLoad: Factory functions to instantiate the EventManager.

EventManager.New(): Creates the EventBuilder.

EventBuilder.Str/Int/Int64/Float32/Float64/Bool/Msg: Methods to add data to the event being built. They return the builder itself (*EventBuilder) to allow chaining.

EventBuilder.Add(): Sets the event timestamp, acquires the manager’s lock, appends the completed event to the manager’s record.Events slice, and releases the lock.

EventBuilder.Json(): Sets the timestamp and marshals only the event being built into a JSON string. It does not add the event to the manager’s list. Returns the string and any marshaling error.

EventManager.Close(): Sets the TransactionCloseTimeUTC. Acquires the lock.

EventManager.Json(): Acquires the lock, marshals the entire Events slice from the record into a JSON string, releases the lock. Returns the string and any marshaling error.

EventManager.Elements(): Acquires the lock, creates and returns a copy of the Events slice, releases the lock. Returning a copy prevents external code from modifying the manager’s internal state directly.

EventManager.Record(): Returns a copy of the underlying BillingRecord struct, allowing access to TransactionID, StartTime, etc., without allowing modification of the manager’s internal record pointer.


How to Use (Example):

Go

package main

import (
"fmt"
"log"
"myproject/addievents" // Assuming your library is in this path
"time"
)

func main() {
transactionId := "TXN-12345-ABC"
asrVendor := "VendorA"
callSeconds := 125

	// --- Create a new EventManager ---
	fmt.Println("--- Creating New Manager ---")
	eventManager := addievents.Create(transactionId)

	// Add some events using the builder pattern
	eventManager.New().
		Str("TYPE", "ASR").
		Str("MODE", "START").
		Str("VENDOR", asrVendor).
		Msg("ASR Vendor Started").
		Add()

	// Simulate some work
	time.Sleep(50 * time.Millisecond)

	eventManager.New().
		Str("TYPE", "TTS").
		Str("MODE", "PROCESS").
		Str("VENDOR", "VendorB").
		Int("Characters", 85).
		Msg("TTS processing segment").
		Add()

	// Simulate more work
	time.Sleep(60 * time.Millisecond)

	eventManager.New().
		Str("TYPE", "ASR").
		Str("MODE", "STOP").
		Str("VENDOR", asrVendor).
		Int("Seconds", callSeconds).
		Msg("ASR Vendor Stopped").
		Add()

	// --- Get JSON for a single event without adding it ---
	fmt.Println("\n--- Generating Single Event JSON ---")
	singleEventJson, err := eventManager.New().
		Str("TYPE", "SYSTEM").
		Str("COMPONENT", "BILLING_CHECK").
		Bool("PASSED", true).
		Msg("Pre-close check").
		Json()
	if err != nil {
		log.Fatalf("Failed to generate single event JSON: %v", err)
	}
	fmt.Println(singleEventJson) // Shows JSON for just this system event

	// --- Close the transaction (set end time) ---
	eventManager.Close()

	// --- Get all events as JSON list ---
	fmt.Println("\n--- Getting All Events as JSON List ---")
	allEventsJson, err := eventManager.Json()
	if err != nil {
		log.Fatalf("Failed to get all events JSON: %v", err)
	}
	fmt.Println(allEventsJson) // Shows JSON array of the 3 added events

	// --- Get all events as Struct slice ---
	fmt.Println("\n--- Getting All Events as Struct Slice ---")
	allEventsStructs := eventManager.Elements()
	fmt.Printf("Got %d events as structs.\n", len(allEventsStructs))
	for i, evt := range allEventsStructs {
		fmt.Printf("Event %d: Time=%s, Msg=%s, Fields=%v\n",
			i+1,
			evt.Timestamp.Format(time.RFC3339Nano),
			evt.Message,
			evt.Fields,
		)
	}

    // --- Get the full Billing Record ---
    fmt.Println("\n--- Getting Billing Record ---")
    record := eventManager.Record()
    fmt.Printf("Record Id: %s\n", record.TransactionID)
    fmt.Printf("Record Start: %s\n", record.TransactionStartTimeUTC.Format(time.RFC3339Nano))
    if record.TransactionCloseTimeUTC != nil {
        fmt.Printf("Record Close: %s\n", record.TransactionCloseTimeUTC.Format(time.RFC3339Nano))
    }
    fmt.Printf("Record has %d events (in copy).\n", len(record.Events))


	// --- Example: CreateLoad ---
	fmt.Println("\n--- Creating Manager with Loaded Events ---")
	existingEvents := []addievents.Event{
		{Timestamp: time.Now().UTC().Add(-1 * time.Hour), Fields: map[string]interface{}{"TYPE": "LOAD", "STEP": 1}, Message: "Loaded event 1"},
		{Timestamp: time.Now().UTC().Add(-30 * time.Minute), Fields: map[string]interface{}{"TYPE": "LOAD", "STEP": 2, "VALID": true}, Message: "Loaded event 2"},
	}
	loadedManager := addievents.CreateLoad("TXN-LOAD-678", existingEvents)

	// Add a new event to the loaded manager
	loadedManager.New().Str("TYPE", "POST_LOAD").Msg("Event added after loading").Add()

	loadedJson, _ := loadedManager.Json()
	fmt.Println(loadedJson) // Shows 3 events (2 loaded + 1 new)
}