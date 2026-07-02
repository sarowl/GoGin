// middlewares/basic-auth.go
package middlewares

import "github.com/gin-gonic/gin"

func BasicAuth() gin.HandlerFunc {
	return gin.BasicAuth(gin.Accounts{
		"admin": "password", // Replace with your desired username and password
	})
}
