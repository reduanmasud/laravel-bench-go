package completions

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	return complete(r, db.Values{"completed_at": date.Now(r)})
}

func Destroy(r *web.Request) *web.Response {
	return complete(r, db.Values{"completed_at": nil})
}

func complete(r *web.Request, values db.Values) *web.Response {
	todo, err := model.FromRoute[models.Todo](r, "todo")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &todo, values); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/todos")
}
