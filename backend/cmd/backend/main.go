package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"os"

	apphandler "backend/internal/app/handler"
	"backend/internal/app/service"
	dynamorepo "backend/internal/infrastructure/dynamodb"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	ddbsdk "github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func main() {
	tableName := os.Getenv("DYNAMODB_TABLE")
	if tableName == "" {
		log.Fatal("DYNAMODB_TABLE environment variable is required")
	}

	ctx := context.Background()
	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		log.Fatalf("aws config: %v", err)
	}

	ddb := ddbsdk.NewFromConfig(cfg)
	repo := dynamorepo.NewGameRepository(ddb, tableName)
	svc := service.NewGameService(repo)
	h := apphandler.NewAPIGatewayHandler(svc)

	if os.Getenv("LOCAL_HTTP") == "1" {
		runLocalHTTP(h)
		return
	}

	lambda.Start(h.Handle)
}

func runLocalHTTP(h *apphandler.APIGatewayHandler) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		payload, _ := io.ReadAll(r.Body)

		req := events.APIGatewayProxyRequest{
			HTTPMethod: r.Method,
			Path:       r.URL.Path,
			Body:       string(payload),
		}

		resp, err := h.Handle(r.Context(), req)
		if err != nil {
			log.Printf("handler error: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("internal error"))
			return
		}

		for k, v := range resp.Headers {
			w.Header().Set(k, v)
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write([]byte(resp.Body))
	})

	addr := ":8080"
	log.Printf("local server started on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("local server failed: %v", err)
	}
}
