package handler

import (
	"fmt"
	"strconv"

	"perch/internal/models"
	"perch/internal/repository/sqlite"
	"perch/internal/templates/pages"

	"github.com/gofiber/fiber/v2"
)

type ReelHandler struct {
	reels  *sqlite.ReelsRepo
	brands *sqlite.BrandsRepo
}

func (h *ReelHandler) Register(r fiber.Router) {
	r.Get("/", h.List)
	r.Get("/new", h.New)
	r.Post("/", h.Create)
	r.Get("/:id/edit", h.Edit)
	r.Post("/:id", h.Update)
	r.Post("/:id/delete", h.Delete)
}

func (h *ReelHandler) List(c *fiber.Ctx) error {
	reels, err := h.reels.List(c.Context())
	if err != nil {
		return err
	}
	return render(c, pages.ReelsList(reels))
}

func (h *ReelHandler) New(c *fiber.Ctx) error {
	if c.Get("HX-Request") == "" {
		return c.Redirect("/reels")
	}
	brands, err := h.brands.List(c.Context())
	if err != nil {
		return err
	}
	return render(c, pages.ReelFormDialog(models.Reel{}, brands, ""))
}

func (h *ReelHandler) Create(c *fiber.Ctx) error {
	r, errMsg := reelFromForm(c)
	if errMsg != "" {
		brands, _ := h.brands.List(c.Context())
		return render(c, pages.ReelFormDialog(r, brands, errMsg))
	}
	created, err := h.reels.Create(c.Context(), r)
	if err != nil {
		brands, _ := h.brands.List(c.Context())
		return render(c, pages.ReelFormDialog(r, brands, err.Error()))
	}
	full, err := h.reels.Get(c.Context(), created.ID)
	if err != nil {
		return err
	}
	c.Set("HX-Retarget", "#reels-tbody")
	c.Set("HX-Reswap", "afterbegin")
	c.Set("HX-Trigger", "closeDialog")
	return render(c, pages.ReelRowPartial(*full))
}

func (h *ReelHandler) Edit(c *fiber.Ctx) error {
	if c.Get("HX-Request") == "" {
		return c.Redirect("/reels")
	}
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.ErrBadRequest
	}
	r, err := h.reels.Get(c.Context(), id)
	if err != nil {
		return fiber.ErrNotFound
	}
	brands, err := h.brands.List(c.Context())
	if err != nil {
		return err
	}
	return render(c, pages.ReelFormDialog(*r, brands, ""))
}

func (h *ReelHandler) Update(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.ErrBadRequest
	}
	r, errMsg := reelFromForm(c)
	r.ID = id
	if errMsg != "" {
		brands, _ := h.brands.List(c.Context())
		return render(c, pages.ReelFormDialog(r, brands, errMsg))
	}
	if err := h.reels.Update(c.Context(), r); err != nil {
		brands, _ := h.brands.List(c.Context())
		return render(c, pages.ReelFormDialog(r, brands, err.Error()))
	}
	full, err := h.reels.Get(c.Context(), id)
	if err != nil {
		return err
	}
	c.Set("HX-Retarget", fmt.Sprintf("#reel-%d", id))
	c.Set("HX-Reswap", "outerHTML")
	c.Set("HX-Trigger", "closeDialog")
	return render(c, pages.ReelRowPartial(*full))
}

func (h *ReelHandler) Delete(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.ErrBadRequest
	}
	if err := h.reels.Delete(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusOK)
}

func reelFromForm(c *fiber.Ctx) (models.Reel, string) {
	name := c.FormValue("name")
	if name == "" {
		return models.Reel{}, "Назва — обов'язкове поле"
	}
	r := models.Reel{Name: name}
	if v := c.FormValue("brand_id"); v != "" {
		if id, err := strconv.Atoi(v); err == nil && id > 0 {
			r.BrandID = &id
		}
	}
	if v := c.FormValue("reel_size"); v != "" {
		if size, err := strconv.Atoi(v); err == nil {
			r.ReelSize = &size
		}
	}
	if v := c.FormValue("bearing_count"); v != "" {
		r.BearingCount = &v
	}
	if v := c.FormValue("gear_rate"); v != "" {
		r.GearRate = &v
	}
	if v := c.FormValue("bought_at"); v != "" {
		r.BoughtAt = &v
	}
	if v := c.FormValue("notes"); v != "" {
		r.Notes = &v
	}
	return r, ""
}
