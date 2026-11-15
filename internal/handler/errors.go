package handler

import (
	"database/sql"
	"errors"
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// ErrorHandler — глобальний обробник помилок Fiber. Відповідь — простий текст,
// який показує клієнт (див. обробник htmx:responseError у layouts/base.templ).
func ErrorHandler(c *fiber.Ctx, err error) error {
	var fe *fiber.Error
	if errors.As(err, &fe) {
		return c.Status(fe.Code).SendString(fe.Message)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return c.Status(fiber.StatusNotFound).SendString("Запис не знайдено")
	}
	if isForeignKeyError(err) {
		return c.Status(fiber.StatusConflict).
			SendString("Неможливо видалити: запис використовується в інших даних")
	}
	log.Printf("%s %s: %v", c.Method(), c.Path(), err)
	return c.Status(fiber.StatusInternalServerError).SendString("Внутрішня помилка сервера")
}

// isForeignKeyError: ON DELETE RESTRICT повертає SQLITE_CONSTRAINT_TRIGGER,
// відкладена перевірка — SQLITE_CONSTRAINT_FOREIGNKEY, тому дивимось на базовий код + текст.
func isForeignKeyError(err error) bool {
	var se *sqlite.Error
	return errors.As(err, &se) &&
		se.Code()&0xff == sqlite3.SQLITE_CONSTRAINT &&
		strings.Contains(se.Error(), "FOREIGN KEY")
}
