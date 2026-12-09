package commet

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func newAccessCheckClient(t *testing.T, handler http.HandlerFunc, options ...Option) (*Client, *httptest.Server) {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := New("ck_test_123", append([]Option{WithTelemetry(false), WithRetries(0)}, options...)...)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	client.http.baseURL = server.URL + "/api/v1"
	client.http.sleep = func(time.Duration) {}

	return client, server
}

func respondServiceUnavailable(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusServiceUnavailable)
	_, _ = w.Write([]byte(`{"error":{"type":"internal_error","code":"service_unavailable"}}`))
}

func TestUsageCheckGrantsAccessWithFallbackOnA5xxWithTheDefaultQuantity(t *testing.T) {
	client, _ := newAccessCheckClient(t, respondServiceUnavailable)

	check, err := client.Usage.Check(context.Background(), &CheckUsageAvailabilityParams{
		CustomerID:  "cus_1",
		FeatureCode: "api_calls",
	})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}

	fallback, ok := check.AsUsageCheckFallback()
	if !ok {
		t.Fatalf("check.Value = %T, want UsageCheckFallback", check.Value)
	}
	want := UsageCheckFallback{Allowed: true, Fallback: true, FeatureCode: "api_calls", Quantity: 1}
	if fallback != want {
		t.Errorf("fallback = %+v, want %+v", fallback, want)
	}
}

func TestUsageCheckKeepsTheQuantitySentWhenTheNetworkFails(t *testing.T) {
	client, server := newAccessCheckClient(t, respondServiceUnavailable)
	server.Close()

	check, err := client.Usage.Check(context.Background(), &CheckUsageAvailabilityParams{
		CustomerID:  "cus_1",
		FeatureCode: "api_calls",
		Quantity:    intPtr(5),
	})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}

	fallback, ok := check.AsUsageCheckFallback()
	if !ok {
		t.Fatalf("check.Value = %T, want UsageCheckFallback", check.Value)
	}
	want := UsageCheckFallback{Allowed: true, Fallback: true, FeatureCode: "api_calls", Quantity: 5}
	if fallback != want {
		t.Errorf("fallback = %+v, want %+v", fallback, want)
	}
}

func TestFeatureAccessGetGrantsAccessWithFallbackWhenCommetDoesNotAnswer(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
		options []Option
	}{
		{
			name: "timeout",
			handler: func(_ http.ResponseWriter, r *http.Request) {
				<-r.Context().Done()
			},
			options: []Option{WithTimeout(10 * time.Millisecond)},
		},
		{
			name: "5xx without JSON",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/html")
				w.WriteHeader(http.StatusBadGateway)
				_, _ = w.Write([]byte("<html>Bad gateway</html>"))
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newAccessCheckClient(t, tc.handler, tc.options...)

			access, err := client.FeatureAccess.Get(context.Background(), "seats", &GetFeatureAccessParams{
				CustomerID: "cus_1",
			})
			if err != nil {
				t.Fatalf("Get: %v", err)
			}

			fallback, ok := access.AsFeatureAccessFallback()
			if !ok {
				t.Fatalf("access.Value = %T, want FeatureAccessFallback", access.Value)
			}
			want := FeatureAccessFallback{Allowed: true, Fallback: true, Code: "seats"}
			if fallback != want {
				t.Errorf("fallback = %+v, want %+v", fallback, want)
			}
		})
	}
}

func TestUsageCheckRetriesBeforeAnsweringWithTheFallback(t *testing.T) {
	var requests atomic.Int32
	client, _ := newAccessCheckClient(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		respondServiceUnavailable(w, r)
	}, WithRetries(2))

	check, err := client.Usage.Check(context.Background(), &CheckUsageAvailabilityParams{
		CustomerID:  "cus_1",
		FeatureCode: "api_calls",
	})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}

	if _, ok := check.AsUsageCheckFallback(); !ok {
		t.Fatalf("check.Value = %T, want UsageCheckFallback", check.Value)
	}
	if got := requests.Load(); got != 3 {
		t.Errorf("requests = %d, want 3 (the first attempt and 2 retries)", got)
	}
}

func TestFeatureAccessGetReturnsTheErrorOnA4xxBecauseItIsAnAnswer(t *testing.T) {
	client, _ := newAccessCheckClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"type":"invalid_request_error","code":"not_found","message":"Customer not found"}}`))
	})

	access, err := client.FeatureAccess.Get(context.Background(), "seats", &GetFeatureAccessParams{
		CustomerID: "cus_missing",
	})

	var apiError *CommetError
	if !errors.As(err, &apiError) || apiError.StatusCode != http.StatusNotFound {
		t.Fatalf("err = %v, want a CommetError with status 404", err)
	}
	if access != nil {
		t.Errorf("access = %+v, want nil", access)
	}
}

func TestFeatureAccessGetReturnsTheAnswerWhenCommetAnswers(t *testing.T) {
	client, _ := newAccessCheckClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"feature_access","code":"dark_mode","name":"Dark mode","unitName":null,"allowed":false,"type":"boolean","enabled":false,"livemode":false}`))
	})

	access, err := client.FeatureAccess.Get(context.Background(), "dark_mode", &GetFeatureAccessParams{
		CustomerID: "cus_1",
	})
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	answer, ok := access.AsFeatureAccessVariant1()
	if !ok {
		t.Fatalf("access.Value = %T, want FeatureAccessVariant1", access.Value)
	}
	if answer.Code != "dark_mode" || answer.Allowed {
		t.Errorf("answer = %+v, want dark_mode not allowed", answer)
	}
}

func TestUsageCheckReturnsTheErrorWhenTheCallerCancels(t *testing.T) {
	client, _ := newAccessCheckClient(t, respondServiceUnavailable)
	cancelledContext, cancel := context.WithCancel(context.Background())
	cancel()

	check, err := client.Usage.Check(cancelledContext, &CheckUsageAvailabilityParams{
		CustomerID:  "cus_1",
		FeatureCode: "api_calls",
	})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if check != nil {
		t.Errorf("check = %+v, want nil", check)
	}
}

func TestFeatureAccessGetReturnsTheErrorWhenTheCodeDoesNotFormAURL(t *testing.T) {
	client, _ := newAccessCheckClient(t, respondServiceUnavailable)

	access, err := client.FeatureAccess.Get(context.Background(), "seats%zz", &GetFeatureAccessParams{
		CustomerID: "cus_1",
	})

	if err == nil {
		t.Fatalf("access = %+v, want an error for a code that does not form a URL", access)
	}
	if access != nil {
		t.Errorf("access = %+v, want nil", access)
	}
}
