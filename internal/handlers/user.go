package handlers

import (
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"evoting-ika-smauctaf-backend/internal/models"
	"evoting-ika-smauctaf-backend/internal/response"
	"evoting-ika-smauctaf-backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserHandler struct {
	DB         *gorm.DB
	Audit      *services.AuditService
	Activation *services.ActivationService
}

func NewUserHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{
		DB:         db,
		Audit:      services.NewAuditService(db),
		Activation: services.NewActivationService(db),
	}
}

type LoginInput struct {
	Identifier string `json:"identifier"`
	Email      string `json:"email"`
	Number     string `json:"number"`
	Password   string `json:"password" binding:"required"`
}

type UserInput struct {
	Name      string  `json:"name" binding:"required"`
	Email     *string `json:"email"`
	Password  string  `json:"password"`
	IDBatch   *string `json:"id_batch"`
	NameBatch *string `json:"name_batch"`
	Number    *string `json:"number"`
	Role      string  `json:"role"`
}

type UpdateUserInput struct {
	Name     string  `json:"name"`
	Email    *string `json:"email"`
	Password string  `json:"password"`
	IDBatch  *string `json:"id_batch"`
	Number   *string `json:"number"`
	Role     string  `json:"role"`
}

type ChangePasswordInput struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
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
	if err := h.DB.Preload("Batch").Where("email = ? OR number = ?", identifier, identifier).First(&user).Error; err != nil {
		response.JSONError(c, http.StatusUnauthorized, "Kredensial tidak valid", nil)
		return
	}

	if !user.IsActivated() {
		response.JSONError(c, http.StatusForbidden, "Akun Anda belum diaktivasi. Silakan gunakan tautan aktivasi yang diberikan panitia.", nil)
		return
	}

	if !user.CheckPassword(input.Password) {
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

	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    &user.ID,
		UserName:  user.Name,
		UserRole:  user.Role,
		Action:    "LOGIN",
		Entity:    "auth",
		EntityID:  user.ID,
		Details:   fmt.Sprintf("Pengguna %s (%s) berhasil login", user.Name, user.Role),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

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
	actorID, actorRole := getActorContext(c)
	if input.Role != "" {
		if actorRole == "operator" {
			role = "voter" // Operator hanya berwenang membuat voter
		} else {
			role = input.Role
		}
	}

	var idBatchPtr *string
	if role == "voter" {
		resolvedID, err := h.resolveVoterBatchID(input)
		if err != nil {
			response.JSONError(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		idBatchPtr = resolvedID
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

	password := strings.TrimSpace(input.Password)
	if role == "admin" && password == "" {
		response.JSONError(c, http.StatusBadRequest, "Kata sandi wajib diisi untuk akun admin", nil)
		return
	}

	var activatedAt *time.Time
	if password != "" {
		now := time.Now().UTC()
		activatedAt = &now
	}

	user := models.User{
		Name:         input.Name,
		Email:        emailPtr,
		Number:       numberPtr,
		PasswordHash: password,
		Role:         role,
		IDBatch:      idBatchPtr,
		ActivatedAt:  activatedAt,
	}

	var activationResult *services.ActivationLinkResult
	if err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		if user.ActivatedAt == nil {
			if user.IDBatch != nil {
				var batch models.Batch
				if err := tx.First(&batch, "id = ?", *user.IDBatch).Error; err == nil {
					user.Batch = &batch
				}
			}
			res, err := h.Activation.GenerateForUserTx(tx, &user, actorID, actorRole)
			if err != nil {
				return err
			}
			activationResult = res
		}
		return nil
	}); err != nil {
		log.Printf("[ERROR] Gagal membuat user di database: %v", err)
		response.JSONError(c, http.StatusInternalServerError, "Terjadi kesalahan sistem saat membuat pengguna", nil)
		return
	}

	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "CREATE",
		Entity:    "user",
		EntityID:  user.ID,
		Details:   fmt.Sprintf("Membuat pengguna baru: %s (%s)", user.Name, user.Role),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	respData := gin.H{
		"user_id":   user.ID,
		"activated": user.IsActivated(),
	}
	if activationResult != nil {
		respData["activation_url"] = activationResult.ActivationURL
		respData["expires_at"] = activationResult.ExpiresAt
	}

	response.JSONCreated(c, respData, "User dibuat")
}

/* Function 2.5 : Add Multiple Users */
func (h *UserHandler) AddMultipleUsers(c *gin.Context) {
	var inputs []UserInput
	if err := c.ShouldBindJSON(&inputs); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), nil)
		return
	}

	actorID, actorRole := getActorContext(c)

	activationLinks := make([]services.ActivationLinkResult, 0)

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
			if actorRole == "operator" {
				role = "voter" // Operator hanya berwenang membuat voter
			} else {
				role = input.Role
			}
		}

		password := strings.TrimSpace(input.Password)
		if role == "admin" && password == "" {
			response.JSONError(c, http.StatusBadRequest, fmt.Sprintf("Baris %d: Kata sandi wajib diisi untuk akun admin", i+1), nil)
			return
		}

		var idBatchPtr *string
		if role == "voter" {
			resolvedID, err := h.resolveVoterBatchID(input)
			if err != nil {
				response.JSONError(c, http.StatusBadRequest, fmt.Sprintf("Baris %d: %s", i+1, err.Error()), nil)
				return
			}
			idBatchPtr = resolvedID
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

		var activatedAt *time.Time
		if password != "" {
			now := time.Now().UTC()
			activatedAt = &now
		}

		user := models.User{
			Name:         input.Name,
			Email:        emailPtr,
			Number:       numberPtr,
			PasswordHash: password,
			Role:         role,
			IDBatch:      idBatchPtr,
			ActivatedAt:  activatedAt,
		}

		if err := h.DB.Transaction(func(tx *gorm.DB) error {
			if err := tx.Create(&user).Error; err != nil {
				return err
			}
			if user.ActivatedAt == nil {
				if user.IDBatch != nil {
					var batch models.Batch
					if err := tx.First(&batch, "id = ?", *user.IDBatch).Error; err == nil {
						user.Batch = &batch
					}
				}
				res, err := h.Activation.GenerateForUserTx(tx, &user, actorID, actorRole)
				if err != nil {
					return err
				}
				activationLinks = append(activationLinks, *res)
			}
			return nil
		}); err != nil {
			log.Printf("[ERROR] Gagal membuat batch user di database: %v", err)
			response.JSONError(c, http.StatusInternalServerError, "Terjadi kesalahan sistem saat memproses data pengguna", nil)
			return
		}
	}

	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "CREATE",
		Entity:    "user",
		Details:   fmt.Sprintf("Membuat %d pengguna baru secara batch", len(inputs)),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONCreated(c, gin.H{
		"created_count":    len(inputs),
		"activation_links": activationLinks,
	}, "Users dibuat")
}

func (h *UserHandler) resolveVoterBatchID(input UserInput) (*string, error) {
	if input.NameBatch != nil && strings.TrimSpace(*input.NameBatch) != "" {
		cleanName := strings.TrimSpace(*input.NameBatch)
		var batch models.Batch
		if err := h.DB.Where("LOWER(name) = LOWER(?)", cleanName).First(&batch).Error; err != nil {
			return nil, fmt.Errorf("Batch dengan nama '%s' tidak ditemukan", cleanName)
		}
		return &batch.ID, nil
	}

	if input.IDBatch != nil && strings.TrimSpace(*input.IDBatch) != "" {
		cleanBatchID := strings.TrimSpace(*input.IDBatch)
		var batch models.Batch
		if err := h.DB.First(&batch, "id = ?", cleanBatchID).Error; err != nil {
			return nil, fmt.Errorf("Batch dengan ID %s tidak ditemukan", cleanBatchID)
		}
		return &batch.ID, nil
	}

	return nil, fmt.Errorf("Nama Angkatan (name_batch) wajib diisi untuk voter")
}

/* Function 3: Get Users */
func (h *UserHandler) GetUsers(c *gin.Context) {
	var users []models.User
	query := h.DB.Model(&models.User{}).Preload("Batch")

	_, actorRole := getActorContext(c)
	if actorRole == "operator" {
		query = query.Where("users.role = 'voter'")
	} else if role := c.Query("role"); role != "" {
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

	// Filter berdasarkan Status Aktivasi (pending / active)
	switch strings.ToLower(strings.TrimSpace(c.Query("status"))) {
	case "pending":
		query = query.Where("users.activated_at IS NULL")
	case "active":
		query = query.Where("users.activated_at IS NOT NULL")
	}

	// Filter pencarian umum (Nama / Email / Nomor HP)
	if search := c.Query("search"); search != "" {
		term := "%" + search + "%"
		query = query.Where("users.name ILIKE ? OR users.email ILIKE ? OR users.number ILIKE ?", term, term, term)
	} else if q := c.Query("q"); q != "" {
		term := "%" + q + "%"
		query = query.Where("users.name ILIKE ? OR users.email ILIKE ? OR users.number ILIKE ?", term, term, term)
	}

	// Check if pagination is requested or disabled
	pageStr := c.Query("page")
	limitStr := c.Query("limit")
	allStr := c.Query("all")

	if allStr == "true" {
		if err := query.Order("users.id ASC").Find(&users).Error; err != nil {
			response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil data user", nil)
			return
		}
		response.JSONSuccess(c, users, "")
		return
	}

	// Default pagination
	page := 1
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	limit := 10
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		limit = l
	}
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit

	var total int64
	if err := query.Count(&total).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghitung total data user", nil)
		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	if err := query.Order("users.id ASC").Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengambil data user", nil)
		return
	}

	response.JSONPaginated(c, users, response.PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}, "")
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
	if err := h.DB.First(&user, "id = ?", c.Param("id")).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "User tidak ditemukan", nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	if actorRole == "operator" {
		if user.Role != "voter" {
			response.JSONError(c, http.StatusForbidden, "Operator hanya berwenang mengubah data voter", nil)
			return
		}
	}

	var input UpdateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: "+err.Error(), nil)
		return
	}

	if actorRole == "operator" && input.Role != "" && input.Role != "voter" {
		response.JSONError(c, http.StatusForbidden, "Operator tidak dapat mengubah peran pengguna", nil)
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
		if actorRole == "operator" {
			user.Role = "voter"
		} else {
			user.Role = input.Role
		}
	}
	if input.IDBatch != nil {
		cleanBatchID := strings.TrimSpace(*input.IDBatch)
		if cleanBatchID == "" || user.Role == "admin" || user.Role == "operator" {
			user.IDBatch = nil
		} else {
			var batch models.Batch
			if err := h.DB.First(&batch, "id = ?", cleanBatchID).Error; err != nil {
				response.JSONError(c, http.StatusBadRequest, "Angkatan tidak ditemukan", nil)
				return
			}
			user.IDBatch = &cleanBatchID
		}
	}
	if input.Password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			response.JSONError(c, http.StatusInternalServerError, "Gagal mengenkripsi kata sandi", nil)
			return
		}
		user.PasswordHash = string(hashed)
		if user.ActivatedAt == nil {
			now := time.Now().UTC()
			user.ActivatedAt = &now
			// Cabut token aktivasi pending jika admin menetapkan password secara langsung
			_ = h.DB.Model(&models.UserActivationToken{}).
				Where("user_id = ? AND used_at IS NULL AND revoked_at IS NULL", user.ID).
				Update("revoked_at", now).Error
		}
	}

	if err := h.DB.Save(&user).Error; err != nil {
		log.Printf("[ERROR] Gagal memperbarui user ID %s di database: %v", user.ID, err)
		response.JSONError(c, http.StatusInternalServerError, "Terjadi kesalahan sistem saat memperbarui data pengguna", nil)
		return
	}

	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "UPDATE",
		Entity:    "user",
		EntityID:  user.ID,
		Details:   fmt.Sprintf("Memperbarui data pengguna: %s", user.Name),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, nil, "User diperbarui")
}

/* Function 3.5: Change Own Password (Authenticated User / Voter) */
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	userID, ok := userIDVal.(string)
	if !exists || !ok || strings.TrimSpace(userID) == "" {
		response.JSONError(c, http.StatusUnauthorized, "Sesi login tidak valid", nil)
		return
	}

	var input ChangePasswordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Kata sandi saat ini dan kata sandi baru wajib diisi", nil)
		return
	}

	if len(input.NewPassword) < 8 {
		response.JSONError(c, http.StatusBadRequest, "Kata sandi baru minimal 8 karakter", nil)
		return
	}
	if input.NewPassword == input.CurrentPassword {
		response.JSONError(c, http.StatusBadRequest, "Kata sandi baru harus berbeda dari kata sandi saat ini", nil)
		return
	}

	var user models.User
	if err := h.DB.First(&user, "id = ?", userID).Error; err != nil {
		response.JSONError(c, http.StatusNotFound, "Pengguna tidak ditemukan", nil)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.CurrentPassword)); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Kata sandi saat ini tidak sesuai", nil)
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal mengenkripsi kata sandi baru", nil)
		return
	}

	if err := h.DB.Model(&user).Update("password_hash", string(hashed)).Error; err != nil {
		log.Printf("[ERROR] Gagal memperbarui kata sandi user ID %s: %v", user.ID, err)
		response.JSONError(c, http.StatusInternalServerError, "Terjadi kesalahan sistem saat memperbarui kata sandi", nil)
		return
	}

	_, actorRole := getActorContext(c)
	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    &user.ID,
		UserRole:  actorRole,
		Action:    "UPDATE_PASSWORD",
		Entity:    "user",
		EntityID:  user.ID,
		Details:   fmt.Sprintf("Pengguna '%s' mengubah kata sandinya sendiri", user.Name),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, nil, "Kata sandi berhasil diperbarui")
}

/* Function 6: Delete User */
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	actorID, actorRole := getActorContext(c)

	if actorRole == "operator" {
		var targetUser models.User
		if err := h.DB.First(&targetUser, "id = ?", id).Error; err == nil && targetUser.Role != "voter" {
			response.JSONError(c, http.StatusForbidden, "Operator hanya berwenang menghapus akun voter", nil)
			return
		}
	}

	if err := h.DB.Delete(&models.User{}, "id = ?", id).Error; err != nil {
		response.JSONError(c, http.StatusInternalServerError, "Gagal menghapus user", nil)
		return
	}

	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "DELETE",
		Entity:    "user",
		EntityID:  id,
		Details:   fmt.Sprintf("Menghapus pengguna dengan ID: %s", id),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, nil, "User dihapus")
}

type BulkDeleteInput struct {
	IDs []string `json:"ids" binding:"required,min=1"`
}

/* Function 7: Bulk Delete Users */
func (h *UserHandler) BulkDeleteUsers(c *gin.Context) {
	var input BulkDeleteInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "Data tidak valid: daftar ID diperlukan", nil)
		return
	}

	actorID, actorRole := getActorContext(c)
	var validIDs []string
	for _, id := range input.IDs {
		trimmed := strings.TrimSpace(id)
		if trimmed == "" {
			continue
		}
		// Cegah user menghapus akunnya sendiri
		if actorID != nil && *actorID == trimmed {
			continue
		}
		validIDs = append(validIDs, trimmed)
	}

	if len(validIDs) == 0 {
		response.JSONError(c, http.StatusBadRequest, "Tidak ada user valid yang dapat dihapus (akun sendiri tidak dapat dihapus)", nil)
		return
	}

	var res *gorm.DB
	if actorRole == "operator" {
		res = h.DB.Delete(&models.User{}, "id IN ? AND role = 'voter'", validIDs)
	} else {
		res = h.DB.Delete(&models.User{}, "id IN ?", validIDs)
	}

	if res.Error != nil {
		log.Printf("[ERROR] Gagal menghapus batch pengguna di database: %v", res.Error)
		response.JSONError(c, http.StatusInternalServerError, "Terjadi kesalahan sistem saat menghapus data pengguna", nil)
		return
	}

	h.Audit.Log(c.Request.Context(), services.AuditLogParams{
		UserID:    actorID,
		UserRole:  actorRole,
		Action:    "DELETE",
		Entity:    "user",
		Details:   fmt.Sprintf("Menghapus %d pengguna sekaligus", res.RowsAffected),
		IPAddress: c.ClientIP(),
		UserAgent: c.Request.UserAgent(),
	})

	response.JSONSuccess(c, gin.H{"deleted_count": res.RowsAffected}, fmt.Sprintf("%d pengguna berhasil dihapus", res.RowsAffected))
}
