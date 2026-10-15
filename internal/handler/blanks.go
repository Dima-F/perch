package handler

import (
	"fmt"
	"strconv"

	"perch/internal/models"
	"perch/internal/repository/sqlite"
	"perch/internal/templates/pages"

	"github.com/gofiber/fiber/v2"
)

type BlankHandler struct {
	blanks     *sqlite.BlanksRepo
	blankTypes *sqlite.BlankTypesRepo
	brands     *sqlite.BrandsRepo
}

func (h *BlankHandler) Register(r fiber.Router) {
	r.Get("/", h.List)
	r.Get("/new", h.New)
	r.Post("/", h.Create)
	r.Get("/:id/edit", h.Edit)
	r.Post("/:id", h.Update)
	r.Post("/:id/delete", h.Delete)
}

func (h *BlankHandler) List(c *fiber.Ctx) error {
	blanks, err := h.blanks.List(c.Context())
	if err != nil {
		return err
	}
	return render(c, pages.BlanksList(blanks))
}

func (h *BlankHandler) New(c *fiber.Ctx) error {
	if c.Get("HX-Request") == "" {
		return c.Redirect("/blanks")
	}
	bts, err := h.blankTypes.List(c.Context())
	if err != nil {
		return err
	}
	brands, err := h.brands.List(c.Context())
	if err != nil {
		return err
	}
	return render(c, pages.BlankFormDialog(models.Blank{}, bts, brands, ""))
}

func (h *BlankHandler) Create(c *fiber.Ctx) error {
	b, errMsg := blankFromForm(c)
	if errMsg != "" {
		bts, _ := h.blankTypes.List(c.Context())
		brands, _ := h.brands.List(c.Context())
		return render(c, pages.BlankFormDialog(b, bts, brands, errMsg))
	}
	created, err := h.blanks.Create(c.Context(), b)
	if err != nil {
		bts, _ := h.blankTypes.List(c.Context())
		brands, _ := h.brands.List(c.Context())
		return render(c, pages.BlankFormDialog(b, bts, brands, err.Error()))
	}
	full, err := h.blanks.Get(c.Context(), created.ID)
	if err != nil {
		return err
	}
	c.Set("HX-Retarget", "#blanks-tbody")
	c.Set("HX-Reswap", "afterbegin")
	c.Set("HX-Trigger", "closeDialog")
	return render(c, pages.BlankRowPartial(*full))
}

func (h *BlankHandler) Edit(c *fiber.Ctx) error {
	if c.Get("HX-Request") == "" {
		return c.Redirect("/blanks")
	}
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.ErrBadRequest
	}
	b, err := h.blanks.Get(c.Context(), id)
	if err != nil {
		return fiber.ErrNotFound
	}
	bts, err := h.blankTypes.List(c.Context())
	if err != nil {
		return err
	}
	brands, err := h.brands.List(c.Context())
	if err != nil {
		return err
	}
	return render(c, pages.BlankFormDialog(*b, bts, brands, ""))
}

func (h *BlankHandler) Update(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.ErrBadRequest
	}
	b, errMsg := blankFromForm(c)
	b.ID = id
	if errMsg != "" {
		bts, _ := h.blankTypes.List(c.Context())
		brands, _ := h.brands.List(c.Context())
		return render(c, pages.BlankFormDialog(b, bts, brands, errMsg))
	}
	if err := h.blanks.Update(c.Context(), b); err != nil {
		bts, _ := h.blankTypes.List(c.Context())
		brands, _ := h.brands.List(c.Context())
		return render(c, pages.BlankFormDialog(b, bts, brands, err.Error()))
	}
	full, err := h.blanks.Get(c.Context(), id)
	if err != nil {
		return err
	}
	c.Set("HX-Retarget", fmt.Sprintf("#blank-%d", id))
	c.Set("HX-Reswap", "outerHTML")
	c.Set("HX-Trigger", "closeDialog")
	return render(c, pages.BlankRowPartial(*full))
}

func (h *BlankHandler) Delete(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.ErrBadRequest
	}
	if err := h.blanks.Delete(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusOK)
}

func blankFromForm(c *fiber.Ctx) (models.Blank, string) {
	name := c.FormValue("name")
	brandID, _ := strconv.Atoi(c.FormValue("brand_id"))
	blankTypeID, _ := strconv.Atoi(c.FormValue("blank_type_id"))
	casting := c.FormValue("casting")
	length := c.FormValue("length")
	if name == "" || brandID == 0 || blankTypeID == 0 || casting == "" || length == "" {
		return models.Blank{Name: name, BrandID: brandID, BlankTypeID: blankTypeID, Casting: casting, Length: length},
			"Назва, бренд, тип, тест та довжина — обов'язкові поля"
	}
	b := models.Blank{
		Name:        name,
		BrandID:     brandID,
		BlankTypeID: blankTypeID,
		Casting:     casting,
		Length:      length,
	}
	if v := c.FormValue("line"); v != "" {
		b.Line = &v
	}
	if v := c.FormValue("bought_at"); v != "" {
		b.BoughtAt = &v
	}
	if v := c.FormValue("notes"); v != "" {
		b.Notes = &v
	}
	return b, ""
}
