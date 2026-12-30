package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func fail(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"error": message,
	})
}
func parseID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		fail(c, http.StatusBadRequest, "ID Tidak Valid!")
		return 0, false
	}
	return uint(id), true
}

func dbError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		fail(c, http.StatusNotFound, "Data Tidak Ditemukan")
	case errors.Is(err, gorm.ErrDuplicatedKey):
		fail(c, http.StatusConflict, "Data Suudah Ada!")
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		fail(c, http.StatusConflict, "Data Memiliki Relasi Yang Tidak Valid atau Masih Digunakan!")
	default:
		fail(c, http.StatusInternalServerError, "Terjadi Kesalahan Database!")
	}
}
