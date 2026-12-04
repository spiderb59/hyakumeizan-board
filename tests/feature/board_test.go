package feature_test

import (
	"testing"

	"app/tests"
)

func TestBoardPageRendersWalkingSkeleton(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertOK().
		AssertInertia("Board").
		AssertProp("title", "Hyaku-meizan Board")
}
