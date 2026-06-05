package main

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)	

func processOrderHandler(w http.ResponseWriter, r *http.Request) {
    tracer := otel.Tracer("otel-demo/handlers")
    ctx, span := tracer.Start(r.Context(), "process-order")
    defer span.End()

    // Ajouter des attributs au span
    span.SetAttributes(
        attribute.String("order.id", r.URL.Query().Get("id")),
        attribute.String("user.id", "usr_123"),
    )

    // Span enfant pour une sous-opération
    _, dbSpan := tracer.Start(ctx, "db.query")
    time.Sleep(50 * time.Millisecond) // simuler un appel DB
    dbSpan.SetAttributes(attribute.String("db.statement", "SELECT * FROM orders"))
    dbSpan.End()

    // Marquer une erreur sur le span
    if r.URL.Query().Get("fail") == "true" {
        err := errors.New("order not found")
        span.RecordError(err)
        span.SetStatus(codes.Error, err.Error())
        http.Error(w, err.Error(), 404)
        return
    }

    w.WriteHeader(http.StatusOK)
    fmt.Fprintf(w, `{"status":"ok"}`)
}