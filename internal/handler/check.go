package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type CheckerHandler struct {
	DB *mongo.Client
}
type Book struct {
	Title  string
	Author string
}

func NewCheckerHandler(db *mongo.Client) *CheckerHandler {
	return &CheckerHandler{DB: db}
}

func (h *CheckerHandler) Checker(c *gin.Context) {
	ctx := c.Request.Context()
	coll := h.DB.Database("db").Collection("books")
	doc := Book{Title: "Atonement", Author: "Ian McEwan"}

	result, err := coll.InsertOne(ctx, doc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	fmt.Printf("Inserted document with _id: %v\n", result.InsertedID)
	c.JSON(http.StatusOK, gin.H{
		"status": "Check Database",
	})
}
