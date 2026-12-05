package linkercloud

import (
	"context"
	"net/http"
	"testing"

	"github.com/linkercloud/linker-api-golang/internal/testutil"
)

func TestOrderTransitionsService_GetAvailable(t *testing.T) {
	body := readFixture(t, "order_transitions.json")
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodGet)
		testutil.AssertPath(t, r, "/public-api/v1/orders/ord-1/transition")
		w.Write(body)
	})

	got, err := c.OrderTransitions.GetAvailable(context.Background(), "ord-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.Transitions) != 2 || len(got.AvailableTransitions) != 2 || got.AvailableTransitions[0].Name != "to_verified" || got.Initial != "N" {
		t.Errorf("response: %+v", got)
	}
}

// An order without a workflow gets [] instead of an object.
func TestOrderTransitionsService_GetAvailable_noWorkflow(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("[]"))
	})
	got, err := c.OrderTransitions.GetAvailable(context.Background(), "ord-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil || len(got.Transitions) != 0 || len(got.AvailableTransitions) != 0 {
		t.Errorf("response: %+v", got)
	}
}

func TestOrderTransitionsService_Apply(t *testing.T) {
	c, _ := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		testutil.AssertMethod(t, r, http.MethodPost)
		testutil.AssertPath(t, r, "/public-api/v1/orders/ord-1/transitions/ship")
		w.WriteHeader(http.StatusOK)
	})

	if err := c.OrderTransitions.Apply(context.Background(), "ord-1", "ship"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
