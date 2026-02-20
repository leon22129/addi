package TOOLS

import (
	"bytes"
	"context"
	"fmt"
	"github.com/rs/zerolog/log"
	"io"
	"time"

	"cloud.google.com/go/storage"
)

func CreateBucketProxy_URL(baseUrl string, bucket string, name string) string {
	return "http://" + baseUrl + "/proxy/" + bucket + "/" + name
}

func PublishToBucket_Google(bucket string, name string, data []byte) error {

	if bucket == "" {
		log.Info().Str("bucket", bucket).Msg("Bucket Name is empty - not publishing")
		return nil
	}

	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		return fmt.Errorf("storage.NewClient: %w", err)
	}
	defer client.Close()

	buf := bytes.NewBuffer(data)

	ctx, cancel := context.WithTimeout(ctx, time.Second*50)
	defer cancel()

	// Upload an object with storage.Writer.
	wc := client.Bucket(bucket).Object(name).NewWriter(ctx)
	wc.ChunkSize = 0 // note retries are not supported for chunk size 0.

	if _, err = io.Copy(wc, buf); err != nil {
		return fmt.Errorf("io.Copy: %w", err)
	}
	// Data can continue to be added to the file until the writer is closed.
	if err := wc.Close(); err != nil {
		return fmt.Errorf("Writer.Close: %w", err)
	}
	log.Info().Str("TranscriptionId", name).Msgf("Transcript uploaded to %v.", bucket)

	return nil
}

func GetFromBucket_Google(project string, bucket string, name string) ([]byte, error) {

	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("storage.NewClient: %w", err)
	}
	defer client.Close()

	rc, err := client.Bucket(bucket).Object(name).NewReader(ctx)
	if err != nil {
		return nil, fmt.Errorf("storage.NewClient: %w", err)
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return nil, fmt.Errorf("storage.NewClient: %w", err)
	}

	log.Info().Str("TranscriptionId", name).Msgf("Transcript read from %v.", bucket)

	return data, nil
}
