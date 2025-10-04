package main

import (
	"bytes"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConvertHandler_Smoke(t *testing.T) {
	src := makeSamplePNG(t)

	targets := []string{"jpg", "png", "webp"}

	for _, tgt := range targets {
		t.Run(tgt, func(t *testing.T) {
			body := &bytes.Buffer{}
			writer := multipart.NewWriter(body)

			part, err := writer.CreateFormFile("image", "sample.png")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write(src); err != nil {
				t.Fatal(err)
			}

			_ = writer.WriteField("format", tgt)
			_ = writer.WriteField("quality", "high")

			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}

			req := httptest.NewRequest("POST", "/convert", body)
			req.Header.Set("Content-Type", writer.FormDataContentType())

			rr := httptest.NewRecorder()
			logger := testingLogger()
			handler := makeConvertHandler(logger)

			handler.ServeHTTP(rr, req)

			res := rr.Result()
			defer res.Body.Close()

			if res.StatusCode != http.StatusOK {
				t.Fatalf("expected status 200, got %d, body: %s", res.StatusCode, rr.Body.String())
			}

			ct := res.Header.Get("Content-Type")
			wantCT := contentTypeForFormat(tgt)
			if ct != wantCT {
				t.Fatalf("expected Content-Type %s, got %s", wantCT, ct)
			}

			out, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatal(err)
			}
			if len(out) == 0 {
				t.Fatalf("empty response body for target %s", tgt)
			}
		})
	}
}

func testingLogger() *log.Logger {
	return log.New(io.Discard, "", 0)
}
