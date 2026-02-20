package XServer

import (
	"cloud.google.com/go/storage"
	"context"
	router "github.com/julienschmidt/httprouter"
	"github.com/rs/zerolog/log"
	"io"
	"net/http"
	"strings"
)

func Proxy_Serve(w http.ResponseWriter, r *http.Request, params router.Params) {

	header := w.Header()
	header.Add("Access-Control-Allow-Methods", "POST, GET, OPTIONS, DELETE")
	header.Add("Access-Control-Allow-Origin", "*")
	header.Add("Access-Control-Max-Age", "3600")
	header.Add("Access-Control-Allow-Headers", "access-control-allow-origin, x-requested-with, content-type")

	bucket := params.ByName("Bucket")
	name := params.ByName("Name")

	if strings.Contains(name, ".pdf") {
		w.Header().Set("Content-Type", "application/pdf")
	} else if strings.Contains(name, ".docx") {
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
	} else if strings.Contains(name, ".png") {
		w.Header().Set("Content-Type", "image/png")
	} else {
		w.Header().Set("Content-Type", "text/html")
	}

	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		// TODO: Handle error.
	}

	//	bkt := client.Bucket("searchdemo_as")
	//  bkt := client.Bucket("kia_round2")

	bkt := client.Bucket(bucket)

	rdr, err := bkt.Object(name).NewReader(ctx)
	if err != nil {
		log.Info().
			Str("bucket", bucket).
			Str("name", name).
			Msgf("Proxy URL: Google Bucket Object Reader: %v", err)
		w.WriteHeader(404)
		return
	}
	defer rdr.Close()

	slurp, err := io.ReadAll(rdr)

	w.Write(slurp)

}
