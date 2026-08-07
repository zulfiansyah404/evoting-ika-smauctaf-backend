package handlers

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"evoting-ika-smauctaf-backend/internal/models"
	"evoting-ika-smauctaf-backend/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type UserHandler struct {
	DB *gorm.DB
}

func NewUserHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{DB: db}
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

/* Function 1: Login */
func (h *UserHandler) Login(c *gin.Context) {
	var input LoginInput

	fmt.Println(input)
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	var user models.User
	if err := h.DB.Where("email = ?", input.Email).First(&user).Error; err != nil || !user.CheckPassword(input.Password) {
		response.JSONError(c, http.StatusUnauthorized, "Kredensial tidak valid", nil)
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})
	tokenString, _ := token.SignedString([]byte(os.Getenv("JWT_SECRET")))

	response.JSONSuccess(c, gin.H{"token": tokenString}, "login successful")
}

/* Function 2: Add User */
func (h *UserHandler) AddUser(c *gin.Context) {
	var newUser models.User
	if err := c.ShouldBindJSON(&newUser); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid", nil)
		return
	}
	h.DB.Create(&newUser)
	response.JSONCreated(c, gin.H{"user_id": newUser.ID}, "User dibuat")
}

/* Function 3: Get Users */
func (h *UserHandler) GetUsers(c *gin.Context) {
	var users []models.User
	if err := h.DB.Find(&users).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil data user", nil)
		return
	}
	response.JSONSuccess(c, users, "")
}

/* Function 4: Get User by ID */
func (h *UserHandler) GetUserByID(c *gin.Context) {
	var user models.User
	if err := h.DB.First(&user, c.Param("id")).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "User tidak ditemukan", nil)
		return
	}
	response.JSONSuccess(c, user, "")
}

/* Function 5: Update User */
func (h *UserHandler) UpdateUser(c *gin.Context) {
	var user models.User
	if err := h.DB.First(&user, c.Param("id")).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "User tidak ditemukan", nil)
		return
	}

	var input models.User
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid", nil)
		return
	}

	h.DB.Model(&user).Updates(input)
	response.JSONSuccess(c, nil, "User diperbarui")
}

/* Function 6: Delete User */
func (h *UserHandler) DeleteUser(c *gin.Context) {
	if err := h.DB.Delete(&models.User{}, c.Param("id")).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghapus user", nil)
		return
	}
	response.JSONSuccess(c, nil, "User dihapus")
}
