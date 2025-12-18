package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Book struct {
	Title  string
	Author string
	UUID   string
}

var books = []Book{
	{Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", UUID: uuid.New().String()},
	{Title: "To Kill a Mockingbird", Author: "Harper Lee", UUID: uuid.New().String()},
	{Title: "1984", Author: "George Orwell", UUID: uuid.New().String()},
	{Title: "Pride and Prejudice", Author: "Jane Austen", UUID: uuid.New().String()},
	{Title: "The Catcher in the Rye", Author: "J.D.	 Salinger", UUID: uuid.New().String()},
}

func main() {
	router := gin.Default()
	router.GET("/books", getBooks)
	router.Run("localhost:8080")
}

func getBooks(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, books)
}
