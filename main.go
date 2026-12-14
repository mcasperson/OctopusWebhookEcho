package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sort"

	"github.com/gin-gonic/gin"
)

func echo(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.String(http.StatusBadRequest, "failed to read body: %v", err)
		return
	}

	fmt.Printf("=== POST %s ===\n", c.Request.URL.RequestURI())

	keys := make([]string, 0, len(c.Request.Header))
	for k := range c.Request.Header {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, v := range c.Request.Header[k] {
			fmt.Printf("%s: %s\n", k, v)
		}
	}
	fmt.Printf("\n%s\n\n", body)

	c.Status(http.StatusOK)
}

func main() {
	r := gin.Default()

	// Catch-all for POST requests on any path.
	r.NoRoute(func(c *gin.Context) {
		if c.Request.Method == http.MethodPost {
			echo(c)
			return
		}
		c.Status(http.StatusNotFound)
	})
	r.POST("/", echo)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(r.Run(":" + port))
}
