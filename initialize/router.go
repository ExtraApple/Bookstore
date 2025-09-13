package initialize

import (
	"mybookstore/api"
	"mybookstore/middleware"

	"github.com/gin-gonic/gin"
)

func Routers() *gin.Engine {
	r := gin.Default()

	public := r.Group("/api")
	{
		public.POST("/register", api.Register)
		public.POST("/login", api.Login)

	}

	book := r.Group("/books")
	{
		book.POST("/", api.CreateBook)
		book.GET("/:id", api.GetBook)
		book.GET("/", api.ListBooks)
		book.PUT("/", api.UpdateBook)
		book.DELETE("/:id", api.DeleteBook)
	}
	protected := r.Group("/api/admin")

	protected.Use(middleware.JWTAuth())
	{
		protected.GET("/", api.Login)

	}

	return r
}
