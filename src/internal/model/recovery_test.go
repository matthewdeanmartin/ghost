package model

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRecoveryRetriesInterruptedInference(t *testing.T) {
	for _, mode := range []string{"lost", "offline", "busy", "still down", "props", "tokens", "slot"} {
		t.Run(mode, func(t *testing.T) {
			requests, attempts := 0, 0
			var body string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				raw, _ := io.ReadAll(r.Body)
				requests++
				if requests == 1 {
					body = string(raw)
				} else if body != string(raw) {
					t.Error("changed request")
				}
				if mode == "busy" {
					http.Error(w, "loading", 503)
					return
				}
				if requests == 1 || mode == "still down" {
					conn, _, err := w.(http.Hijacker).Hijack()
					if err != nil {
						t.Error(err)
						return
					}
					conn.Close()
					return
				}
				fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}],"input_tokens":15,"default_generation_settings":{"n_ctx":100}}`)
			}))
			defer srv.Close()
			c := New(srv.URL, "test", 32, 0, time.Second)
			c.Recover = func(context.Context) bool { attempts++; return mode != "offline" }
			ctx := context.Background()
			var err error
			switch mode {
			case "props":
				_, err = c.ContextSize(ctx)
			case "tokens":
				_, err = c.InputTokens(ctx, []Message{{Role: "user", Content: "test"}})
			case "slot":
				_, err = c.SaveSlot(ctx, "one")
			default:
				_, err = c.Complete(ctx, []Message{{Role: "user", Content: "test"}}, "")
			}
			switch mode {
			case "busy", "slot":
				if attempts != 0 || requests != 1 || err == nil {
					t.Fatal(requests, attempts, err)
				}
			case "offline":
				if attempts != 1 || requests != 1 || err == nil {
					t.Fatal(requests, attempts, err)
				}
			case "still down":
				if attempts != 1 || requests != 2 || err == nil {
					t.Fatal(requests, attempts, err)
				}
			default:
				if attempts != 1 || requests != 2 || err != nil {
					t.Fatal(requests, attempts, err)
				}
			}
		})
	}
}
