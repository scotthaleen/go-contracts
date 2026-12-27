package cases

import (
	"github.com/labstack/echo/v4"
	app "github.com/scotthaleen/go-app"
)

func handle(c echo.Context) error {
	_ = app.MustGet[string](c.Request().Context()) // want "APP002"
	return nil
}
