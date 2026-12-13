package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheHomePageNamesTheRuntime(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Home").AssertProp("runtime", "Laravel Go")
}

func TestTheTodosTableIsSeeded(t *testing.T) {
	client := tests.New(t)

	client.AssertDatabaseCount("todos", models.TodoSeedCount)
	client.AssertDatabaseHas("todos", db.Values{"id": 1, "title": "Early cleanup 1", "completed_at": nil})
	client.AssertDatabaseMissing("todos", db.Values{"id": 3, "completed_at": nil})
}

func TestTheListShowsTheNewestTodos(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)

	client.Get("/todos").AssertOK().AssertInertia("Todos/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("search", "").Count("todos", models.TodoPageSize).Equals("todos.0.id", todo.ID)
		})
}

func TestTodosCanBeSearchedByTitle(t *testing.T) {
	client := tests.New(t)
	client.Post("/todos", url.Values{"title": {"Record the video"}}).AssertRedirect("/todos")

	client.Get("/todos?search=the+video").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("search", "the video").Count("todos", 1).Equals("todos.0.title", "Record the video")
		})
}

func TestASearchShowsTheNewestMatchingTodos(t *testing.T) {
	client := tests.New(t)

	client.Get("/todos?search=invoice").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("todos", models.TodoPageSize).Equals("todos.0.title", "Hard invoice 9997")
		})
}

func TestATodoCanBeAdded(t *testing.T) {
	client := tests.New(t)

	client.Post("/todos", url.Values{"title": {"Record the video"}}).AssertRedirect("/todos")

	client.AssertDatabaseHas("todos", db.Values{"title": "Record the video", "completed_at": nil})
}

func TestATodoNeedsATitle(t *testing.T) {
	client := tests.New(t)

	client.From("/todos").Post("/todos", url.Values{"title": {""}}).AssertRedirectBackWithErrors("title")

	client.AssertDatabaseCount("todos", models.TodoSeedCount)
}

func TestATodoCanBeCompletedAndReopened(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)

	client.Post("/todos/"+itoa(todo.ID)+"/completion", nil).AssertRedirect("/todos")
	client.AssertDatabaseMissing("todos", db.Values{"id": todo.ID, "completed_at": nil})

	client.Delete("/todos/" + itoa(todo.ID) + "/completion").AssertRedirect("/todos")
	client.AssertDatabaseHas("todos", db.Values{"id": todo.ID, "completed_at": nil})
}

func TestATodoCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	todo := client.Create(factories.Todo)

	client.Delete("/todos/" + itoa(todo.ID)).AssertRedirect("/todos")

	client.AssertDatabaseMissing("todos", db.Values{"id": todo.ID})
}

func TestAMissingTodoIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.Delete("/todos/999999").AssertNotFound()
}
