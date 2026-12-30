package handlers

import (
	"blog-api/models"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ArticleHandler struct {
	db *gorm.DB
}

func NewArticleHandler(db *gorm.DB) *ArticleHandler {
	return &ArticleHandler{db: db}
}

type articleInput struct {
	Title      string `json:"title" binding:"required,max=255"`
	Content    string `json:"content" binding:"required"`
	CategoryID uint   `json:"category_id" binding:"required"`
	TagIDs     []uint `json:"tag_ids"`
}

var errInvalidCategory = errors.New("Kategori tidak ditemukan!")
var errInvalidTags = errors.New("Satu atau beberapa Tag tidak ditemukan!")

func bindArticle(c *gin.Context, input *articleInput) bool {
	if err := c.ShouldBindJSON(input); err != nil || strings.TrimSpace(input.Title) == "" || strings.TrimSpace(input.Content) == "" {
		fail(c, 400, "Judul, konten, dan category_id wajib valid!")
		return false
	}
	return true
}

func loadArticleRelations(db *gorm.DB, input articleInput) ([]models.Tag, error) {
	var category models.Category
	if err := db.First(&category, input.CategoryID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errInvalidCategory
		}
		return nil, err
	}

	ids := make([]uint, 0, len(input.TagIDs))
	seen := make(map[uint]bool)

	for _, id := range input.TagIDs {
		if id == 0 {
			return nil, errInvalidTags
		}

		if !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}

	tags := make([]models.Tag, 0)
	if len(ids) == 0 {
		return tags, nil
	}

	if err := db.Where("id IN ?", ids).Find(&tags).Error; err != nil {
		return nil, err
	}

	if len(tags) != len(ids) {
		return nil, errInvalidTags
	}

	return tags, nil
}

func articleError(c *gin.Context, err error) {
	if errors.Is(err, errInvalidCategory) || errors.Is(err, errInvalidTags) {
		fail(c, 400, err.Error())
		return
	}
	dbError(c, err)
}

func articleQuery(db *gorm.DB) *gorm.DB {
	return db.Preload("user", func(query *gorm.DB) *gorm.DB {
		return query.Select("id", "name", "created_at", "updated_at")
	}).Preload("Category").Preload("Tags")
}

func (h *ArticleHandler) Index(c *gin.Context) {
	articles := make([]models.Article, 0)

	if err := articleQuery(h.db).Order("id desc").Find(&articles).Error; err != nil {
		dbError(c, err)
		return
	}

	c.JSON(http.StatusOK, articles)
}

func (h *ArticleHandler) Show(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var article models.Article
	if err := articleQuery(h.db).First(&article, id).Error; err != nil {
		dbError(c, err)
		return
	}

	c.JSON(http.StatusOK, article)
}

func (h *ArticleHandler) Create(c *gin.Context) {
	var input articleInput
	if !bindArticle(c, &input) {
		return
	}

	article := models.Article{
		Title:      strings.TrimSpace(input.Title),
		Content:    input.Content,
		CategoryID: input.CategoryID,
		UserID:     c.GetUint("user_id"),
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		tags, err := loadArticleRelations(tx, input)
		if err != nil {
			return err
		}

		if err := tx.Omit("tags").Create(&article).Error; err != nil {
			return err
		}

		if err := tx.Model(&article).Omit("Tags.*").Association("Tags").Replace(tags); err != nil {
			return err
		}

		return articleQuery(tx).First(&article, article.ID).Error
	})

	if err != nil {
		articleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, article)

}

func (h *ArticleHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var input articleInput
	if !bindArticle(c, &input) {
		return
	}

	var article models.Article
	if err := h.db.First(&article, id).Error; err != nil {
		dbError(c, err)
		return
	}

	if article.UserID != c.GetUint("user_id") {
		fail(c, 403, "Hanya penulis yang dapat mengubah artikel!")
		return
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		tags, err := loadArticleRelations(tx, input)
		if err != nil {
			return err
		}

		result := tx.Model(&article).Updates(map[string]interface{}{
			"title":       strings.TrimSpace(input.Title),
			"content":     input.Content,
			"category_id": input.CategoryID,
		})

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		if err := tx.Model(&article).Omit("Tags.*").Association("Tags").Replace(tags); err != nil {
			return err
		}

		return articleQuery(tx).First(&article, article.ID).Error
	})

	if err != nil {
		articleError(c, err)
		return
	}

	c.JSON(http.StatusOK, article)
}

func (h *ArticleHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var article models.Article
	if err := h.db.First(&article, id).Error; err != nil {
		dbError(c, err)
		return
	}

	if article.UserID != c.GetUint("user_id") {
		fail(c, 403, "Hanya penulis yang dapat menghapus artikel!")
		return
	}

	result := h.db.Delete(&article)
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
