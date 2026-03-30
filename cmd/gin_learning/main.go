package main

import (
	"gin-learning/internal/routers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	s := gin.Default()
	s.Use(cors.Default())
	routers.SetRouter(s)
	s.Run()
}
