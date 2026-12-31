package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// mimeProblemJSON is the media type for error responses defined by RFC 9457.
const mimeProblemJSON = "application/problem+json"

// Problem describes an error as defined by RFC 9457.
type Problem struct {
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
}

// respondProblem writes an error using the media type the client prefers.
//
// c.Negotiate only knows how to render Gin's built-in media types and answers
// 406 for any other, even when it is offered. For a custom media type, use
// c.NegotiateFormat to choose the format and then render it yourself.
func respondProblem(c *gin.Context, status int, detail string) {
	format := c.NegotiateFormat(mimeProblemJSON, gin.MIMEJSON)
	if format == "" {
		c.AbortWithStatus(http.StatusNotAcceptable)
		return
	}

	// Set the header before rendering: c.JSON keeps an existing Content-Type.
	// Don't call c.AbortWithStatus or c.AbortWithError first, because they send
	// the headers immediately and later changes are ignored.
	c.Header("Content-Type", format)
	c.AbortWithStatusJSON(status, Problem{
		Title:  http.StatusText(status),
		Status: status,
		Detail: detail,
	})
}

func setupRouter() *gin.Engine {
	router := gin.Default()

	router.GET("/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		if id != "1" {
			respondProblem(c, http.StatusNotFound, "user "+id+" does not exist")
			return
		}

		// The built-in media types can be handled by c.Negotiate.
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered: []string{gin.MIMEJSON, gin.MIMEYAML},
			Data:    gin.H{"id": id, "name": "Gin"},
		})
	})

	return router
}

func main() {
	router := setupRouter()
	_ = router.Run(":8080")
}
