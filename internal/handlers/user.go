package handlers

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"evoting-ika-smauctaf-backend/internal/models"
	"evoting-ika-smauctaf-backend/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserHandler struct {
	DB *gorm.DB
}

func NewUserHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{DB: db}
}

type LoginInput struct {
	Identifier string `json:"identifier"`
	Email      string `json:"email"`
	Number     string `json:"number"`
	Password   string `json:"password" binding:"required"`
}

type UserInput struct {
	Name     string  `json:"name" binding:"required"`
	Email    *string `json:"email"`
	Password string  `json:"password" binding:"required"`
	IDBatch  uint    `json:"id_batch"`
	Number   *string `json:"number"`
	Role     string  `json:"role"`
}

type UpdateUserInput struct {
	Name     string  `json:"name"`
	Email    *string `json:"email"`
	Password string  `json:"password"`
	IDBatch  *uint   `json:"id_batch"`
	Number   *string `json:"number"`
	Role     string  `json:"role"`
}

/* Function 1: Login */
func (h *UserHandler) Login(c *gin.Context) {
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), nil)
		return
	}

	identifier := strings.TrimSpace(input.Identifier)
	if identifier == "" {
		if strings.TrimSpace(input.Email) != "" {
			identifier = strings.TrimSpace(input.Email)
		} else if strings.TrimSpace(input.Number) != "" {
			identifier = strings.TrimSpace(input.Number)
		}
	}

	if identifier == "" {
		response.JSONError(c, http.StatusBadRequest, "Email atau nomor telepon harus diisi", nil)
		return
	}

	var user models.User
	if err := h.DB.Preload("Batch").Where("email = ? OR number = ?", identifier, identifier).First(&user).Error; err != nil || !user.CheckPassword(input.Password) {
		response.JSONError(c, http.StatusUnauthorized, "Kredensial tidak valid", nil)
		return
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"role":    user.Role,
		"name":    user.Name,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}

	if user.Batch != nil {
		claims["batch_id"] = user.Batch.ID
		claims["batch_name"] = user.Batch.Name
		claims["batch_number"] = user.Batch.Number
		claims["batch_branch"] = user.Batch.Branch
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString([]byte(os.Getenv("JWT_SECRET")))

	response.JSONSuccess(c, gin.H{"token": tokenString}, "login successful")
}

/* Function 2: Add User */
func (h *UserHandler) AddUser(c *gin.Context) {
	var input UserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), nil)
		return
	}

	var emailPtr, numberPtr *string
	if input.Email != nil && strings.TrimSpace(*input.Email) != "" {
		clean := strings.TrimSpace(*input.Email)
		emailPtr = &clean
	}
	if input.Number != nil && strings.TrimSpace(*input.Number) != "" {
		clean := strings.TrimSpace(*input.Number)
		numberPtr = &clean
	}

	if emailPtr == nil && numberPtr == nil {
		response.JSONError(c, http.StatusBadRequest, "Minimal satu dari Email atau Nomor Telepon harus diisi", nil)
		return
	}

	role := "voter"
	if input.Role != "" {
		role = input.Role
	}

	var idBatchPtr *uint
	if role != "admin" {
		if input.IDBatch == 0 {
			response.JSONError(c, http.StatusBadRequest, "ID Angkatan wajib diisi untuk voter", nil)
			return
		}
		var batch models.Batch
		if err := h.DB.First(&batch, input.IDBatch).Error; err != nil {
			response.JSONError(c, http.StatusBadRequest, "Batch dengan ID yang diberikan tidak ditemukan", nil)
			return
		}
		idBatchPtr = &input.IDBatch
	}

	if emailPtr != nil {
		var existingUser models.User
		if err := h.DB.Where("email = ?", *emailPtr).First(&existingUser).Error; err == nil {
			response.JSONError(c, http.StatusConflict, fmt.Sprintf("Email %s sudah digunakan", *emailPtr), nil)
			return
		}
	}

	if numberPtr != nil {
		var existingUser models.User
		if err := h.DB.Where("number = ?", *numberPtr).First(&existingUser).Error; err == nil {
			response.JSONError(c, http.StatusConflict, fmt.Sprintf("Nomor %s sudah digunakan", *numberPtr), nil)
			return
		}
	}

	user := models.User{
		Name:         input.Name,
		Email:        emailPtr,
		Number:       numberPtr,
		PasswordHash: input.Password,
		Role:         role,
		IDBatch:      idBatchPtr,
	}

	if err := h.DB.Create(&user).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal membuat user: "+err.Error(), nil)
		return
	}
	response.JSONCreated(c, gin.H{"user_id": user.ID}, "User dibuat")
}

/* Function 2.5 : Add Multiple Users */
func (h *UserHandler) AddMultipleUsers(c *gin.Context) {
	var inputs []UserInput
	if err := c.ShouldBindJSON(&inputs); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), nil)
		return
	}

	for i, input := range inputs {
		var emailPtr, numberPtr *string
		if input.Email != nil && strings.TrimSpace(*input.Email) != "" {
			clean := strings.TrimSpace(*input.Email)
			emailPtr = &clean
		}
		if input.Number != nil && strings.TrimSpace(*input.Number) != "" {
			clean := strings.TrimSpace(*input.Number)
			numberPtr = &clean
		}

		if emailPtr == nil && numberPtr == nil {
			response.JSONError(c, http.StatusBadRequest, fmt.Sprintf("Baris %d: Minimal satu dari Email atau Nomor Telepon harus diisi", i+1), nil)
			return
		}

		role := "voter"
		if input.Role != "" {
			role = input.Role
		}

		var idBatchPtr *uint
		if role != "admin" {
			if input.IDBatch == 0 {
				response.JSONError(c, http.StatusBadRequest, fmt.Sprintf("Baris %d: ID Angkatan wajib diisi untuk voter", i+1), nil)
				return
			}
			var batch models.Batch
			if err := h.DB.First(&batch, input.IDBatch).Error; err != nil {
				response.JSONError(c, http.StatusBadRequest, fmt.Sprintf("Baris %d: Batch dengan ID %d tidak ditemukan", i+1, input.IDBatch), nil)
				return
			}
			idBatchPtr = &input.IDBatch
		}

		if emailPtr != nil {
			var existingUser models.User
			if err := h.DB.Where("email = ?", *emailPtr).First(&existingUser).Error; err == nil {
				response.JSONError(c, http.StatusConflict, fmt.Sprintf("Email %s sudah digunakan", *emailPtr), nil)
				return
			}
		}

		if numberPtr != nil {
			var existingUser models.User
			if err := h.DB.Where("number = ?", *numberPtr).First(&existingUser).Error; err == nil {
				response.JSONError(c, http.StatusConflict, fmt.Sprintf("Nomor %s sudah digunakan", *numberPtr), nil)
				return
			}
		}

		user := models.User{
			Name:         input.Name,
			Email:        emailPtr,
			Number:       numberPtr,
			PasswordHash: input.Password,
			Role:         role,
			IDBatch:      idBatchPtr,
		}

		if err := h.DB.Create(&user).Error; err != nil {
			response.JSONError(c, http.StatusInternalServerError, "Gagal membuat user: "+err.Error(), nil)
			return
		}
	}
	response.JSONCreated(c, nil, "Users dibuat")
}

/* Function 3: Get Users */
func (h *UserHandler) GetUsers(c *gin.Context) {
	var users []models.User
	query := h.DB.Model(&models.User{}).Preload("Batch")

	// Filter berdasarkan role (voter/admin)
	if role := c.Query("role"); role != "" {
		query = query.Where("users.role = ?", role)
	}

	// Filter berdasarkan ID Angkatan
	if batchID := c.Query("id_batch"); batchID != "" {
		query = query.Where("users.id_batch = ?", batchID)
	} else if batchID := c.Query("batch_id"); batchID != "" {
		query = query.Where("users.id_batch = ?", batchID)
	}

	// Filter berdasarkan Nama Angkatan
	if batchName := c.Query("batch_name"); batchName != "" {
		query = query.Joins("LEFT JOIN batches ON batches.id = users.id_batch").
			Where("batches.name ILIKE ?", "%"+batchName+"%")
	}

	// Filter pencarian umum (Nama / Email / Nomor HP)
	if search := c.Query("search"); search != "" {
		term := "%" + search + "%"
		query = query.Where("users.name ILIKE ? OR users.email ILIKE ? OR users.number ILIKE ?", term, term, term)
	} else if q := c.Query("q"); q != "" {
		term := "%" + q + "%"
		query = query.Where("users.name ILIKE ? OR users.email ILIKE ? OR users.number ILIKE ?", term, term, term)
	}

	if err := query.Order("users.id ASC").Find(&users).Error; err != nil {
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

	var input UpdateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), nil)
		return
	}

	// Cek jika email diganti dan bentrok dengan user lain
	if input.Email != nil {
		clean := strings.TrimSpace(*input.Email)
		if clean != "" {
			var existing models.User
			if err := h.DB.Where("email = ? AND id != ?", clean, user.ID).First(&existing).Error; err == nil {
				response.JSONError(c, http.StatusConflict, "Email sudah digunakan", nil)
				return
			}
			user.Email = &clean
		} else {
			user.Email = nil
		}
	}

	// Cek jika nomor diganti dan bentrok dengan user lain
	if input.Number != nil {
		clean := strings.TrimSpace(*input.Number)
		if clean != "" {
			var existing models.User
			if err := h.DB.Where("number = ? AND id != ?", clean, user.ID).First(&existing).Error; err == nil {
				response.JSONError(c, http.StatusConflict, "Nomor sudah digunakan", nil)
				return
			}
			user.Number = &clean
		} else {
			user.Number = nil
		}
	}

	if user.Email == nil && user.Number == nil {
		response.JSONError(c, http.StatusBadRequest, "User harus memiliki minimal email atau nomor telepon", nil)
		return
	}

	if input.Name != "" {
		user.Name = input.Name
	}
	if input.Role != "" {
		user.Role = input.Role
	}
	if input.IDBatch != nil {
		if *input.IDBatch == 0 || user.Role == "admin" {
			user.IDBatch = nil
		} else {
			var batch models.Batch
			if err := h.DB.First(&batch, *input.IDBatch).Error; err != nil {
				response.JSONError(c, http.StatusBadRequest, "Angkatan tidak ditemukan", nil)
				return
			}
			user.IDBatch = input.IDBatch
		}
	}
	if input.Password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			response.JSONError(c, http.StatusInternalServerError, "Gagal mengenkripsi kata sandi", nil)
			return
		}
		user.PasswordHash = string(hashed)
	}

	if err := h.DB.Save(&user).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal memperbarui user: "+err.Error(), nil)
		return
	}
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
