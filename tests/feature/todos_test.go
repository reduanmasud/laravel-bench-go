package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func TestTheHomePageNamesTheRuntime(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Home").AssertProp("runtime", "Laravel Go")
}

func TestTodosAreListed(t *testing.T) {
	client := tests.New(t)
	client.CreateMany(3, factories.Todo)

	client.Get("/todos").AssertOK().AssertInertia("Todos/Index").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("todos", 3) })
}

func TestATodoCanBeAdded(t *testing.T) {
	client := tests.New(t)

	client.Post("/todos", url.Values{"title": {"Record the video"}}).AssertRedirect("/todos")

	client.AssertDatabaseHas("todos", db.Values{"title": "Record the video", "completed_at": nil})
}

func TestATodoNeedsATitle(t *testing.T) {
	client := tests.New(t)

	client.From("/todos").Post("/todos", url.Values{"title": {""}}).AssertRedirectBackWithErrors("title")

	client.AssertDatabaseEmpty("todos")
}

func TestATodoCanBeCompletedAndReopened(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)

	client.Post("/todos/"+itoa(todo.ID)+"/completion", nil).AssertRedirect("/todos")
	client.AssertDatabaseMissing("todos", db.Values{"id": todo.ID, "completed_at": nil})

	client.Delete("/todos/"+itoa(todo.ID)+"/completion").AssertRedirect("/todos")
	client.AssertDatabaseHas("todos", db.Values{"id": todo.ID, "completed_at": nil})
}

func TestATodoCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)

	client.Delete("/todos/"+itoa(todo.ID)).AssertRedirect("/todos")

	client.AssertDatabaseEmpty("todos")
}

func TestAMissingTodoIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Delete("/todos/999").AssertNotFound()
}
