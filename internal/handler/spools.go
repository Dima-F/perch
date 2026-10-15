package handler

import (
	"fmt"
	"strconv"

	"perch/internal/models"
	"perch/internal/repository/sqlite"
	"perch/internal/templates/pages"

	"github.com/gofiber/fiber/v2"
)

type SpoolHandler struct {
	spools       *sqlite.SpoolsRepo
	reels        *sqlite.ReelsRepo
	braidedLines *sqlite.BraidedLinesRepo
}

func (h *SpoolHandler) Register(r fiber.Router) {
	r.Get("/", h.List)
	r.Get("/new", h.New)
	r.Post("/", h.Create)
	r.Get("/:id/edit", h.Edit)
	r.Post("/:id", h.Update)
	r.Post("/:id/delete", h.Delete)
}

func (h *SpoolHandler) List(c *fiber.Ctx) error {
	spools, err := h.spools.List(c.Context())
	if err != nil {
		return err
	}
	return render(c, pages.SpoolsList(spools))
}

func (h *SpoolHandler) New(c *fiber.Ctx) error {
	if c.Get("HX-Request") == "" {
		return c.Redirect("/spools")
	}
	reels, err := h.reels.List(c.Context())
	if err != nil {
		return err
	}
	braids, err := h.braidedLines.List(c.Context())
	if err != nil {
		return err
	}
	return render(c, pages.SpoolFormDialog(models.Spool{}, reels, braids, ""))
}

func (h *SpoolHandler) Create(c *fiber.Ctx) error {
	s, braidID, errMsg := spoolFromForm(c)
	if errMsg != "" {
		reels, _ := h.reels.List(c.Context())
		braids, _ := h.braidedLines.List(c.Context())
		return render(c, pages.SpoolFormDialog(s, reels, braids, errMsg))
	}
	created, err := h.spools.Create(c.Context(), s, braidID)
	if err != nil {
		reels, _ := h.reels.List(c.Context())
		braids, _ := h.braidedLines.List(c.Context())
		return render(c, pages.SpoolFormDialog(s, reels, braids, err.Error()))
	}
	full, err := h.spools.Get(c.Context(), created.ID)
	if err != nil {
		return err
	}
	c.Set("HX-Retarget", "#spools-tbody")
	c.Set("HX-Reswap", "afterbegin")
	c.Set("HX-Trigger", "closeDialog")
	return render(c, pages.SpoolRowPartial(*full))
}

func (h *SpoolHandler) Edit(c *fiber.Ctx) error {
	if c.Get("HX-Request") == "" {
		return c.Redirect("/spools")
	}
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.ErrBadRequest
	}
	s, err := h.spools.Get(c.Context(), id)
	if err != nil {
		return fiber.ErrNotFound
	}
	reels, err := h.reels.List(c.Context())
	if err != nil {
		return err
	}
	braids, err := h.braidedLines.List(c.Context())
	if err != nil {
		return err
	}
	return render(c, pages.SpoolFormDialog(*s, reels, braids, ""))
}

func (h *SpoolHandler) Update(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.ErrBadRequest
	}
	s, braidID, errMsg := spoolFromForm(c)
	s.ID = id
	if errMsg != "" {
		reels, _ := h.reels.List(c.Context())
		braids, _ := h.braidedLines.List(c.Context())
		return render(c, pages.SpoolFormDialog(s, reels, braids, errMsg))
	}
	if err := h.spools.Update(c.Context(), s, braidID); err != nil {
		reels, _ := h.reels.List(c.Context())
		braids, _ := h.braidedLines.List(c.Context())
		return render(c, pages.SpoolFormDialog(s, reels, braids, err.Error()))
	}
	full, err := h.spools.Get(c.Context(), id)
	if err != nil {
		return err
	}
	c.Set("HX-Retarget", fmt.Sprintf("#spool-%d", id))
	c.Set("HX-Reswap", "outerHTML")
	c.Set("HX-Trigger", "closeDialog")
	return render(c, pages.SpoolRowPartial(*full))
}

func (h *SpoolHandler) Delete(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return fiber.ErrBadRequest
	}
	if err := h.spools.Delete(c.Context(), id); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusOK)
}

func spoolFromForm(c *fiber.Ctx) (models.Spool, int, string) {
	reelID, _ := strconv.Atoi(c.FormValue("reel_id"))
	spoolNumber, _ := strconv.Atoi(c.FormValue("spool_number"))
	size, _ := strconv.Atoi(c.FormValue("size"))
	if reelID == 0 || spoolNumber == 0 || size == 0 {
		return models.Spool{ReelID: reelID, SpoolNumber: spoolNumber, Size: size}, 0,
			"Котушка, номер та розмір — обов'язкові поля"
	}
	s := models.Spool{ReelID: reelID, SpoolNumber: spoolNumber, Size: size}
	if v := c.FormValue("notes"); v != "" {
		s.Notes = &v
	}
	braidID, _ := strconv.Atoi(c.FormValue("braid_id"))
	return s, braidID, ""
}
