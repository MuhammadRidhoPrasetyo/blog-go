package handlers

import (
	"blog-api/models"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db *gorm.DB
}

func NewAuthHandler(db *gorm.DB) *AuthHandler {
	return &AuthHandler{db: db}
}

type registerInput struct {
	Name     string `json:"name" binding:"required,max=100"`
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,min=8"`
}

type loginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var input registerInput

	if err := c.ShouldBindJSON(&input); err != nil || len(input.Password) > 72 || strings.TrimSpace(input.Name) == "" {
		fail(c, http.StatusBadRequest, "Nama, Email, atau password tidaak valid (minimal 8 karakter, maksimal 72 byte")
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(c, 500, "Gagal memproses password")
		return
	}

	user := models.User{
		Name:     strings.TrimSpace(input.Name),
		Email:    strings.ToLower(strings.TrimSpace(input.Email)),
		Password: string(hashed),
	}

	if err := h.db.Create(&user).Error; err != nil {
		dbError(c, err)
		return
	}

	c.JSON(http.StatusCreated, user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var input loginInput
	if err := c.ShouldBindJSON(&input); err != nil || len(input.Password) > 72 {
		fail(c, http.StatusBadRequest, "Email atau password tidak valid!")
		return
	}

	var user models.User
	err := h.db.Where("email = ?", strings.ToLower(strings.TrimSpace(input.Email))).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, 401, "Emaail atau password salah!")
		return
	}

	if err != nil {
		dbError(c, err)
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)) != nil {
		fail(c, 401, "Email atau Password salah!")
		return
	}

	var randomID [32]byte
	if _, err := rand.Read(randomID[:]); err != nil {
		fail(c, 500, "Gagal Membuat Sesi!")
	}

	sessionID := hex.EncodeToString(randomID[:])
	now := time.Now().UTC()
	expires := now.Add(24 * time.Hour).Truncate(time.Second)
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatUint(uint64(user.ID), 10),
		ID:        sessionID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expires),
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		fail(c, 500, "Gagal Membuat Token!")
		return
	}

	session := models.Session{
		ID:        sessionID,
		UserID:    user.ID,
		ExpiresAt: expires,
	}

	if err := h.db.Create(&session).Error; err != nil {
		dbError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":      token,
		"token_type": "Bearer",
		"expires_at": expires,
		"user":       user,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	if err := h.db.Delete(&models.Session{}, "id = ?", c.GetString("session_id")).Error; err != nil {
		dbError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Logout Berhasil!",
	})
}
