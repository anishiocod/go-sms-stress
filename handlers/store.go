package handlers

import (
    "github.com/gin-gonic/gin"
    "net/http"
    "twilio/database"
    "twilio/models"
)

type StoreRequest struct {
    Value string `json:"value" binding:"required"`
}

func StoreValue(c *gin.Context) {
    var req StoreRequest

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    data := models.ValueStore{
        Value: req.Value,
    }

    if err := database.DB.Create(&data).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "stored",
        "data":    data,
    })
}
