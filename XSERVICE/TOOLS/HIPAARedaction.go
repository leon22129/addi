package TOOLS

import (
	"context"
	"fmt"
	"log"

	dlp "cloud.google.com/go/dlp/apiv2"
	"cloud.google.com/go/dlp/apiv2/dlppb"
)

// RedactHIPAAData inspects the provided text for common HIPAA-related sensitive information
// and returns a string with the findings redacted. Each redaction will indicate the InfoType found.
// projectID: Your Google Cloud Project Id.
// textToRedact: The chat message text to be redacted.
func RedactHIPAAData(projectID string, textToRedact string) (string, error) {
	// 0. Basic input validation
	if projectID == "" {
		return "", fmt.Errorf("projectID cannot be empty")
	}
	if textToRedact == "" {
		return "", nil // Nothing to redact
	}

	// 1. Initialize a DLP client.
	ctx := context.Background()
	client, err := dlp.NewClient(ctx)
	if err != nil {
		return "", fmt.Errorf("dlp.NewClient: %w", err)
	}
	defer client.Close()

	// 2. Define the InspectConfig.
	// Specify the InfoTypes to detect. This list is a good starting point for HIPAA.
	// You can find a full list of InfoTypes here: https://cloud.google.com/dlp/docs/infotypes-reference
	infoTypesToDetect := []*dlppb.InfoType{
		{Name: "PERSON_NAME"},
		{Name: "DATE_OF_BIRTH"},
		{Name: "AGE"},
		{Name: "GENDER"},
		{Name: "PHONE_NUMBER"},
		{Name: "EMAIL_ADDRESS"},
		{Name: "US_SOCIAL_SECURITY_NUMBER"},
		{Name: "US_INDIVIDUAL_TAXPAYER_IDENTIFICATION_NUMBER"}, // ITIN
		{Name: "DRIVERS_LICENSE_NUMBER"},
		{Name: "US_PASSPORT"},
		{Name: "STREET_ADDRESS"},
		{Name: "LOCATION"},
		{Name: "MEDICAL_RECORD_NUMBER"},
		{Name: "GENERIC_ID"},
		{Name: "IBAN_CODE"},
		{Name: "SWIFT_CODE"},
		{Name: "CREDIT_CARD_NUMBER"},
		{Name: "IP_ADDRESS"},
		// Consider adding custom InfoTypes if you have specific internal identifiers.
	}

	inspectConfig := &dlppb.InspectConfig{
		InfoTypes:    infoTypesToDetect,
		IncludeQuote: true, // While not strictly needed for this de-id approach, it can be useful for inspection results.
	}

	// 3. Define the DeidentifyConfig.
	// We'll use InfoTypeTransformations to specify a custom replacement string for each InfoType.
	var transformations []*dlppb.InfoTypeTransformations_InfoTypeTransformation

	for _, infoType := range infoTypesToDetect {
		replacementString := fmt.Sprintf("[REDACTED_%s]", infoType.GetName())
		transformation := &dlppb.InfoTypeTransformations_InfoTypeTransformation{
			InfoTypes: []*dlppb.InfoType{ // Apply this transformation specifically to the current infoType
				{Name: infoType.GetName()},
			},
			PrimitiveTransformation: &dlppb.PrimitiveTransformation{
				Transformation: &dlppb.PrimitiveTransformation_ReplaceConfig{
					ReplaceConfig: &dlppb.ReplaceValueConfig{
						NewValue: &dlppb.Value{
							// Corrected line: Use the 'Type' field to set the oneof value.
							Type: &dlppb.Value_StringValue{StringValue: replacementString},
						},
					},
				},
			},
		}
		transformations = append(transformations, transformation)
	}

	deidentifyConfig := &dlppb.DeidentifyConfig{
		Transformation: &dlppb.DeidentifyConfig_InfoTypeTransformations{
			InfoTypeTransformations: &dlppb.InfoTypeTransformations{
				Transformations: transformations,
			},
		},
	}

	// 4. Construct the DeidentifyContentRequest.
	parent := fmt.Sprintf("projects/%s", projectID)
	// For regional endpoints: parent := fmt.Sprintf("projects/%s/locations/YOUR_LOCATION_ID", projectID)

	contentItem := &dlppb.ContentItem{
		DataItem: &dlppb.ContentItem_Value{
			Value: textToRedact,
		},
	}

	req := &dlppb.DeidentifyContentRequest{
		Parent:           parent,
		DeidentifyConfig: deidentifyConfig,
		InspectConfig:    inspectConfig, // InspectConfig is still needed to tell DeidentifyContent what to look for.
		Item:             contentItem,
	}

	// 5. Call the DLP API's DeidentifyContent method.
	resp, err := client.DeidentifyContent(ctx, req)
	if err != nil {
		return "", fmt.Errorf("DeidentifyContent: %w", err)
	}

	// 6. Return the redacted string.
	if resp.GetItem() == nil {
		return "", fmt.Errorf("DeidentifyContent response item is nil")
	}
	return resp.GetItem().GetValue(), nil
}

func main() {
	// --- IMPORTANT ---
	// Replace with your actual Google Cloud Project Id.
	projectID := "your-gcp-project-id"
	// --- IMPORTANT ---

	// Example usage:
	chatMessage1 := "Patient John Doe, DOB 01/15/1975, called about his appointment. His MRN is 12345XYZ. Call him back at 555-123-4567 or john.doe@example.com."
	chatMessage2 := "Dr. Smith reviewed the lab results for Jane P. Sample (MRN: JS9876) from her visit on 2024-03-10. She lives at 123 Main St, Anytown."
	chatMessage3 := "Reminder: Your SSN is needed for verification: 000-00-1234."
	chatMessage4 := "No PII here, just a friendly chat."
	chatMessage5 := "The IP address is 192.168.1.1 and the patient Id is PUID-7890." // Example with GENERIC_ID

	messages := []string{chatMessage1, chatMessage2, chatMessage3, chatMessage4, chatMessage5}

	for i, message := range messages {
		if projectID == "your-gcp-project-id" {
			fmt.Printf("Original Message %d: %s\n", i+1, message)
			fmt.Printf("Redacted Message %d: SKIPPING - Please set your Google Cloud Project Id in the code.\n\n", i+1)
			continue
		}
		fmt.Printf("Original Message %d: %s\n", i+1, message)
		redactedMessage, err := RedactHIPAAData(projectID, message)
		if err != nil {
			// Use log.Printf for errors that shouldn't stop the loop for other messages.
			log.Printf("Failed to redact message %d: %v", i+1, err)
			fmt.Printf("Redacted Message %d: ERROR - %v\n\n", i+1, err)
		} else {
			fmt.Printf("Redacted Message %d: %s\n\n", i+1, redactedMessage)
		}
	}
}

func redaction_test() {
	// --- IMPORTANT ---
	// Replace with your actual Google Cloud Project Id.
	projectID := "???"
	// --- IMPORTANT ---

	// Example usage:
	chatMessage1 := "Patient John Doe, DOB 01/15/1975, called about his appointment. His MRN is 12345XYZ. Call him back at 555-123-4567 or john.doe@example.com."
	chatMessage2 := "Dr. Smith reviewed the lab results for Jane P. Sample (MRN: JS9876) from her visit on 2024-03-10. She lives at 123 Main St, Anytown."
	chatMessage3 := "Reminder: Your SSN is needed for verification: 000-00-1234."
	chatMessage4 := "No PII here, just a friendly chat."

	messages := []string{chatMessage1, chatMessage2, chatMessage3, chatMessage4}

	for i, message := range messages {
		fmt.Printf("Original Message %d: %s\n", i+1, message)
		redactedMessage, err := RedactHIPAAData(projectID, message)
		if err != nil {
			log.Fatalf("Failed to redact message %d: %v", i+1, err)
		}
		fmt.Printf("Redacted Message %d: %s\n\n", i+1, redactedMessage)
	}

	// Example with custom redaction string
	// To do this, you'd modify the RedactConfig inside RedactHIPAAData:
	// RedactConfig: &dlppb.RedactConfig{ReplaceWith: "[SENSITIVE_DATA]"},
	// Then re-run.
}
