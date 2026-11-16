package response

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
)

type Response struct {
    Status    string      `json:"status"`
    Code      int         `json:"code"`
    Message   string      `json:"message,omitempty"`
    Data      interface{} `json:"data,omitempty"`
    Errors    interface{} `json:"errors,omitempty"`
    Meta      interface{} `json:"meta,omitempty"`
    Timestamp string      `json:"timestamp"`
}

func writeJSON(c *gin.Context, code int, payload Response) {
    c.Header("Content-Type", "application/json")
    c.JSON(code, payload)
}

func JSONSuccess(c *gin.Context, data interface{}, msg string) {
    if msg == "" {
        msg = "ok"
    }
    writeJSON(c, http.StatusOK, Response{
        Status:    "success",
        Code:      http.StatusOK,
        Message:   msg,
        Data:      data,
        Timestamp: time.Now().UTC().Format(time.RFC3339),
    })
}

type PaginationMeta struct {
    Page       int   `json:"page"`
    Limit      int   `json:"limit"`
    Total      int64 `json:"total"`
    TotalPages int   `json:"total_pages"`
}

func JSONPaginated(c *gin.Context, data interface{}, meta PaginationMeta, msg string) {
    if msg == "" {
        msg = "ok"
    }
    writeJSON(c, http.StatusOK, Response{
        Status:    "success",
        Code:      http.StatusOK,
        Message:   msg,
        Data:      data,
        Meta:      meta,
        Timestamp: time.Now().UTC().Format(time.RFC3339),
    })
}

func JSONCreated(c *gin.Context, data interface{}, msg string) {
    if msg == "" {
        msg = "created"
    }
    writeJSON(c, http.StatusCreated, Response{
        Status:    "success",
        Code:      http.StatusCreated,
        Message:   msg,
        Data:      data,
        Timestamp: time.Now().UTC().Format(time.RFC3339),
    })
}

func JSONError(c *gin.Context, code int, msg string, errs interface{}) {
    if msg == "" {
        msg = "error"
    }
    if code == 0 {
        code = http.StatusInternalServerError
    }
    writeJSON(c, code, Response{
        Status:    "error",
        Code:      code,
        Message:   msg,
        Errors:    errs,
        Timestamp: time.Now().UTC().Format(time.RFC3339),
    })
}
