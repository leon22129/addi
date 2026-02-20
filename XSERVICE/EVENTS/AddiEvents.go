package AddiEvents

import (
	"encoding/json"
	"sync"
	"time"
)

// Event represents a single recorded event with dynamic fields.
type Event struct {
	Timestamp time.Time              `json:"timestamp"`
	Fields    map[string]interface{} `json:"fields"`
	Message   string                 `json:"message,omitempty"` // Optional message
}

// BillingRecord holds the static transaction information and the list of events.
// This is the structure intended for persistence (e.g., using GORM).
type BillingRecord struct {
	TransactionID           string    `gorm:"primaryKey" json:"transactionId"`
	TransactionStartTimeUTC time.Time `gorm:"index" json:"transactionStartTimeUTC"`
	// Use pointer for CloseTime allow null/unset values until explicitly closed
	TransactionCloseTimeUTC *time.Time `gorm:"index" json:"transactionCloseTimeUTC,omitempty"`
	Events                  []Event    `gorm:"-" json:"events"` // Exclude from direct GORM column, handle separately if storing (e.g., as JSONB or related table)

	// Optional: If storing events as JSON blob directly in the BillingRecord table
	// EventsJSON string `gorm:"type:jsonb" json:"-"`
}

// EventManager manages billing events for a single transaction.
type EventManager struct {
	record *BillingRecord
	mu     sync.Mutex // Protects access to the record's Events slice
}

// EventBuilder facilitates the construction of a single Event using chained methods.
type EventBuilder struct {
	manager *EventManager // Reference back to manager needed for Add()
	event   *Event        // The event being built
}

// --- EventManager Methods ---

// Create initializes a new EventManager for a given transaction Id.
// It sets the TransactionStartTimeUTC to the current time.
func Create(transactionId string) *EventManager {
	record := &BillingRecord{
		TransactionID:           transactionId,
		TransactionStartTimeUTC: time.Now().UTC(),
		Events:                  make([]Event, 0), // Initialize empty slice
	}
	return &EventManager{
		record: record,
	}
}

// CreateLoad initializes an EventManager for a given transaction Id and loads
// a pre-existing list of events.
// It sets the TransactionStartTimeUTC to the current time.
// Note: If loading a truly *persisted* record, you'd typically fetch the
// entire BillingRecord (including its original StartTime) from the database.
// This implementation matches the requested function signature.
func CreateLoad(transactionId string, events []Event) *EventManager {
	// Defensive copy of the input slice
	initialEvents := make([]Event, len(events))
	copy(initialEvents, events)

	record := &BillingRecord{
		TransactionID:           transactionId,
		TransactionStartTimeUTC: time.Now().UTC(), // Or load from storage if applicable
		Events:                  initialEvents,
	}
	return &EventManager{
		record: record,
	}
}

// New starts building a new event associated with this EventManager.
// Returns an EventBuilder for chaining calls like Str, Int, Msg, etc.
func (em *EventManager) New() *EventBuilder {
	return &EventBuilder{
		manager: em,
		event: &Event{
			Fields: make(map[string]interface{}),
			// Timestamp set upon Add() or Json()
		},
	}
}

// Close sets the TransactionCloseTimeUTC on the underlying BillingRecord.
// Typically called before persisting the record.
func (em *EventManager) Close() {
	em.mu.Lock()
	defer em.mu.Unlock()
	now := time.Now().UTC()
	em.record.TransactionCloseTimeUTC = &now
}

// Json returns all recorded events for the transaction as a JSON string.
// Returns an empty list "[]" if no events exist.
func (em *EventManager) Json() (string, error) {
	em.mu.Lock()
	defer em.mu.Unlock()
	// Create a temporary slice to marshal, ensuring thread safety
	eventsToMarshal := make([]Event, len(em.record.Events))
	copy(eventsToMarshal, em.record.Events)

	b, err := json.Marshal(eventsToMarshal)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Elements returns all recorded events as a slice of Event structs.
// Returns a copy of the internal slice for safety.
func (em *EventManager) Elements() []Event {
	em.mu.Lock()
	defer em.mu.Unlock()
	// Return a copy to prevent external modification of the internal slice
	elementsCopy := make([]Event, len(em.record.Events))
	copy(elementsCopy, em.record.Events)
	return elementsCopy
}

// Record returns the underlying BillingRecord.
// Useful if you need access to StartTime, CloseTime, etc.
func (em *EventManager) Record() *BillingRecord {
	// Return a shallow copy for safety, preventing direct modification of manager's pointer
	em.mu.Lock()
	defer em.mu.Unlock()
	recordCopy := *em.record
	// Deep copy the Events slice as well
	recordCopy.Events = em.Elements() // Use existing thread-safe copy method
	return &recordCopy
}

// --- EventBuilder Methods ---

// Str adds a string key-value pair to the event being built.
func (b *EventBuilder) Str(key string, value string) *EventBuilder {
	b.event.Fields[key] = value
	return b
}

// Int adds an integer key-value pair to the event being built.
func (b *EventBuilder) Int(key string, value int) *EventBuilder {
	b.event.Fields[key] = value
	return b
}

// Int64 adds an int64 key-value pair to the event being built.
func (b *EventBuilder) Int64(key string, value int64) *EventBuilder {
	b.event.Fields[key] = value
	return b
}

// Float32 adds a float32 key-value pair to the event being built.
func (b *EventBuilder) Float32(key string, value float32) *EventBuilder {
	b.event.Fields[key] = value
	return b
}

// Float64 adds a float64 key-value pair to the event being built.
func (b *EventBuilder) Float64(key string, value float64) *EventBuilder {
	b.event.Fields[key] = value
	return b
}

// Bool adds a boolean key-value pair to the event being built.
func (b *EventBuilder) Bool(key string, value bool) *EventBuilder {
	b.event.Fields[key] = value
	return b
}

// Msg sets the message for the event being built.
func (b *EventBuilder) Msg(message string) *EventBuilder {
	b.event.Message = message
	return b
}

// Add finalizes the event (sets timestamp) and adds it to the EventManager's list.
func (b *EventBuilder) Add() {
	b.manager.mu.Lock() // Lock the manager's mutex
	defer b.manager.mu.Unlock()

	b.event.Timestamp = time.Now().UTC() // Set timestamp just before adding
	b.manager.record.Events = append(b.manager.record.Events, *b.event)
}

// Json finalizes the event (sets timestamp) and returns it as a JSON string,
// *without* adding it to the EventManager's list.
func (b *EventBuilder) Json() (string, error) {
	// No lock needed here as we are not modifying the shared manager state
	b.event.Timestamp = time.Now().UTC() // Set timestamp for the snapshot

	// Marshal only the single event being built
	eventBytes, err := json.Marshal(b.event)
	if err != nil {
		return "", err
	}
	return string(eventBytes), nil
}
