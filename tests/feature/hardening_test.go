package feature

import (
	"net/http"
	"testing"

	"app/tests"
)

func TestAPIMountainsRateLimit(t *testing.T) {
	client := tests.New(t)

	for i := 0; i < 60; i++ {
		client.Get("/api/mountains").AssertOK()
	}

	client.Get("/api/mountains").AssertStatus(http.StatusTooManyRequests)
}

func TestCustomErrorPageRendersOnNotFound(t *testing.T) {
	client := tests.New(t)

	client.Get("/this-route-does-not-exist").
		AssertStatus(http.StatusNotFound).
		AssertInertia("Error")
}
