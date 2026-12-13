package feature_test

import (
	"testing"

	"app/tests"
)

func TestPlaintextSaysHello(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/plaintext").AssertOK().AssertSee("Hello, World!").AssertHeaderContains("Content-Type", "text/plain")
}

func TestJSONSaysHello(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/json").AssertOK().AssertExactJSON(map[string]string{"message": "Hello, World!"})
}

func TestTheWorldsTableIsSeeded(t *testing.T) {
	client := tests.New(t)

	client.AssertDatabaseCount("worlds", 10000)
	client.GetJSON("/api/worlds").AssertOK().
		AssertJSONCount("", 100).
		AssertJSONPath("0.id", 1).
		AssertJSONPath("0.randomNumber", 7920).
		AssertJSONPath("99.id", 100).
		AssertJSONPath("99.randomNumber", 1901)
}

func TestDBReturnsOneWorld(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/db").AssertOK().
		AssertJSONPathWhere("id", func(id int) bool { return id >= 1 && id <= 10000 }).
		AssertJSONPathWhere("randomNumber", func(n int) bool { return n >= 1 && n <= 10000 })
}

func TestQueriesReturnsTheRequestedCount(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/queries?queries=20").AssertOK().AssertJSONCount("", 20)
	client.GetJSON("/api/queries").AssertOK().AssertJSONCount("", 1)
	client.GetJSON("/api/queries?queries=foo").AssertOK().AssertJSONCount("", 1)
	client.GetJSON("/api/queries?queries=0").AssertOK().AssertJSONCount("", 1)
	client.GetJSON("/api/queries?queries=501").AssertOK().AssertJSONCount("", 500)
}
