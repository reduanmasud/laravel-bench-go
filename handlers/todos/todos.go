package todos

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreTodo struct {
	Title string `json:"title"`
}

func (f *StoreTodo) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	todos, err := model.Query[models.Todo]().
		OrderByDesc("created_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Todos/Index", inertia.Props{"todos": todos})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTodo]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Create(r, &models.Todo{Title: form.Title}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/todos")
}

func Destroy(r *web.Request) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &todo); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/todos")
}
