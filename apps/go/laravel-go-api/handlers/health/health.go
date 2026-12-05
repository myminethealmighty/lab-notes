package health

import (
	"go.laravel.com/db"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	database := "ok"
	if _, err := db.Select[int](r, "select 1"); err != nil {
		database = "error: " + err.Error()
	}

	status := "ok"
	if database != "ok" {
		status = "degraded"
	}

	return web.JSON(map[string]string{
		"status":    status,
		"runtime":   "go",
		"database":  database,
	})
}
