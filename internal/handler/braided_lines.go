package handler

import (
	"fmt"
	"strconv"

	"perch/internal/models"
	"perch/internal/repository/sqlite"
	"perch/internal/templates/pages"

	"github.com/gofiber/fiber/v2"
)

type BraidedLineHandler struct {
	braidedLines *sqlite.BraidedLinesRepo
	brands       *sqlite.BrandsRepo
}

func (h *BraidedLineHandler) Register(r fiber.Router) {
	r.Get("/", h.List)
	r.Get("/new", h.New)
	r.Post("/", h.Create)
	r.Get("/:id/edit", h.Edit)
	r.Post("/:id", h.Update)
	r.Post("/:id/delete", h.Delete)
}

func (h *BraidedLineHandler) List(c *fiber.Ctx) error {
	lines, err := h.braidedLines.List(c.Context())
	if err != nil {
		return err
	}
	return render(c, pages.BraidedLinesList(lines))
}

func (h *BraidedLineHandler) New(c *fiber.Ctx) error {
	if c.Get("HX-Request") == "" {
		return c.Redirect("/braided-lines")
	}
	brands, err := h.brands.List(c.Context())
	if err != nil {
		return err
	}
	return render(c, pages.BraidedLineFormDialog(models.BraidedLine{}, brands, ""))
}

func (h *BraidedLineHandler) Create(c *fiber.Ctx) error {
	bl, errMsg := braidedLineFromForm(c)
	if errMsg != "" {
		brands, _ := h.brands.List(c.Context())
		return render(c, pages.BraidedLineFormDialog(bl, brands, errMsg))
	}
	created, err := h.braidedLines.Create(c.Context(), bl)
	if err != nil {
		brands, _ := h.brands.List(c.Context())
		return render(c, pages.BraidedLineFormDialog(bl, brands, err.Error()))
	}
	full, err := h.braidedLines.Get(c.Context(), created.ID)
	if err != nil {
		return err
	}
	c.Set("HX-Retarget", "#braided-lines-tbody")
	c.Set("HX-Reswap", "afterbegin")
	c.Set("HX-Trigger", "closeDialog")
	return render(c, pages.BraidedLineRowPartial(*full))
}

func (h *BraidedLineHandler) Edit(c *fiber.Ctx) error {
	if c.Get("HX-Request") == "" {
		return c.Redirect("/braided-lines")
	}
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.ErrBadRequest
	}
	bl, err := h.braidedLines.Get(c.Context(), id)
	if err != nil {
		return fiber.ErrNotFound
	}
	brands, err := h.brands.List(c.Context())
	if err != nil {
		return err
	}
	return render(c, pages.BraidedLineFormDialog(*bl, brands, ""))
}

func (h *BraidedLineHandler) Update(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.ErrBadRequest
	}
	bl, errMsg := braidedLineFromForm(c)
	bl.ID = id
	if errMsg != "" {
		brands, _ := h.brands.List(c.Context())
		return render(c, pages.BraidedLineFormDialog(bl, brands, errMsg))
	}
	if err := h.braidedLines.Update(c.Context(), bl); err != nil {
		brands, _ := h.brands.List(c.Context())
		return render(c, pages.BraidedLineFormDialog(bl, brands, err.Error()))
	}
	full, err := h.braidedLines.Get(c.Context(), id)
	if err != nil {
		return err
	}
	c.Set("HX-Retarget", fmt.Sprintf("#braid-%d", id))
	c.Set("HX-Reswap", "outerHTML")
	c.Set("HX-Trigger", "closeDialog")
	return render(c, pages.BraidedLineRowPartial(*full))
}

func (h *BraidedLineHandler) Delete(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.ErrBadRequest
	}
	if err := h.braidedLines.Delete(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusOK)
}

func braidedLineFromForm(c *fiber.Ctx) (models.BraidedLine, string) {
	name := c.FormValue("name")
	brandID, _ := strconv.Atoi(c.FormValue("brand_id"))
	lineWidth := c.FormValue("line_width")
	if name == "" || brandID == 0 || lineWidth == "" {
		return models.BraidedLine{Name: name, BrandID: brandID, LineWidth: lineWidth},
			"Назва, бренд та товщина — обов'язкові поля"
	}
	bl := models.BraidedLine{Name: name, BrandID: brandID, LineWidth: lineWidth}
	if v := c.FormValue("max_load"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			bl.MaxLoad = &f
		}
	}
	if v := c.FormValue("color"); v != "" {
		bl.Color = &v
	}
	if v := c.FormValue("length"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			bl.Length = &n
		}
	}
	if v := c.FormValue("notes"); v != "" {
		bl.Notes = &v
	}
	return bl, ""
}
