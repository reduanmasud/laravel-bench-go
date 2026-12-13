package todos

import (
	"strings"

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

type todoSearch struct {
	Search string `json:"search"`
}

func Index(r *web.Request) *web.Response {
	var params todoSearch
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}
	search := strings.TrimSpace(params.Search)

	todos, err := model.Query[models.Todo]().
		When(search != "", func(q *model.Builder[models.Todo]) *model.Builder[models.Todo] {
			return q.Where("title", "like", "%"+search+"%")
		}).
		OrderByDesc("id").
		Limit(models.TodoPageSize).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Todos/Index", inertia.Props{"search": search, "todos": todos})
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
