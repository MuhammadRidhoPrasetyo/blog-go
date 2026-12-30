package handlers

import (
	"blog-api/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CategoryHandler struct {
	db *gorm.DB
}

func NewCategoryHandler(db *gorm.DB) *CategoryHandler {
	return &CategoryHandler{db: db}
}

type categoryInput struct {
	Name string `json:"name" binding:"required,max=100"`
}

func (h *CategoryHandler) Index(c *gin.Context) {
	items := make([]models.Category, 0)
	if err := h.db.Order("id asc").Find(&items).Error; err != nil {
		dbError(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *CategoryHandler) Show(c *gin.Context) {
	id, ok := parseID(c)

	if !ok {
		return
	}

	var item models.Category
	if err := h.db.First(&item, id).Error; err != nil {
		dbError(c, err)
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *CategoryHandler) Create(c *gin.Context) {
	var input categoryInput
	if err := c.ShouldBindJSON(&input); err != nil || strings.TrimSpace(input.Name) == "" {
		fail(c, 400, "Nama wajib diisi, maksimal 100 karakter!")
		return
	}

	item := models.Category{
		Name: strings.TrimSpace(input.Name),
	}

	if err := h.db.Create(&item).Error; err != nil {
		dbError(c, err)
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *CategoryHandler) Update(c *gin.Context) {
	id, ok := parseID(c)

	if !ok {
		return
	}

	var input categoryInput
	if err := c.ShouldBindJSON(&input); err != nil || strings.TrimSpace(input.Name) == "" {
		fail(c, 400, "Nama wajib diisin, maksimal 100 karakter!")
		return
	}

	var item models.Category
	if err := h.db.First(&item, id).Error; err != nil {
		dbError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)

	if !ok {
		return
	}

	result := h.db.Delete(&models.Category{}, id)
	if result.Error != nil {
		dbError(c, result.Error)
		return
	}

	if result.RowsAffected == 0 {
		fail(c, 404, "Data Tidak Ditemukan!")
		return
	}

	c.Status(http.StatusNoContent)
}
