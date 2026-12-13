package bench

import (
	"math/rand/v2"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type queryCount struct {
	Queries int `json:"queries"`
}

func Plaintext(*web.Request) *web.Response {
	return web.Text("Hello, World!")
}

func JSON(*web.Request) *web.Response {
	return web.JSON(map[string]string{"message": "Hello, World!"})
}

func DB(r *web.Request) *web.Response {
	world, err := randomWorld(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(world)
}

func Queries(r *web.Request) *web.Response {
	var params queryCount
	if err := r.QueryInto(&params); err != nil {
		return web.Fail(err)
	}

	worlds := make([]models.World, 0, clamp(params.Queries))
	for range clamp(params.Queries) {
		world, err := randomWorld(r)
		if err != nil {
			return web.Fail(err)
		}
		worlds = append(worlds, world)
	}

	return web.JSON(worlds)
}

func Worlds(r *web.Request) *web.Response {
	worlds, err := model.Query[models.World]().OrderBy("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(worlds)
}

func randomWorld(r *web.Request) (models.World, error) {
	return model.Find[models.World](r, int64(rand.IntN(models.WorldCount)+1))
}

func clamp(queries int) int {
	return min(max(queries, 1), 500)
}
