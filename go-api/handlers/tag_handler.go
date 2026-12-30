package handlers

import (
	"blog-api/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TagHandler struct {
	db *gorm.DB
}

func NewTagHandler(db *gorm.DB) *TagHandler {
	return &TagHandler{db: db}
}

type tagInput struct {
	Name string `json:"name" binding:"required,max=100"`
}

func (h *TagHandler) Index(c *gin.Context) {
	items := make([]models.Tag, 0)
	if err := h.db.Order("id asc").Find(&items).Error; err != nil {
		dbError(c, err)
		return
	}

	c.JSON(http.StatusOK, items)
}

func (h *TagHandler) Show(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var item models.Tag
	if err := h.db.First(&item, id).Error; err != nil {
		dbError(c, err)
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *TagHandler) Create(c *gin.Context) {
	var input tagInput

	if err := c.ShouldBindJSON(&input); err != nil || strings.TrimSpace(input.Name) == "" {
		fail(c, 400, "Nama wajib diisi, maksimal 100 karakter!")
		return
	}

	item := models.Tag{
		Name: strings.TrimSpace(input.Name),
	}
	if err := h.db.Create(&item).Error; err != nil {
		dbError(c, err)
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *TagHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var input tagInput
	if err := c.ShouldBindJSON(&input); err != nil || strings.TrimSpace(input.Name) == "" {
		fail(c, 400, "Nama wajib diisi, maksimal 100 karakter")
		return
	}

	var item models.Tag
	if err := h.db.First(&item, id).Error; err != nil {
		dbError(c, err)
		return
	}

	if err := h.db.Model(&item).Update("name", strings.TrimSpace(input.Name)).Error; err != nil {
		dbError(c, err)
		return
	}

	c.JSON(http.StatusOK, item)
}

func (h *TagHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	result := h.db.Delete(&models.Tag{}, id)
	if result.Error != nil {
		dbError(c, result.Error)
		return
	}

	if result.RowsAffected == 0 {
		fail(c, 404, "Data tidak ditemukan!")
		return
	}

	c.Status(http.StatusNoContent)
}
