package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type APIResponse struct {
	Result bool        `json:"result"`
	Data   interface{} `json:"data,omitempty"`
	Error  string      `json:"error,omitempty"`
}

func Succes(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, APIResponse{Result: true, Data: data})
}

func Error(c *gin.Context, status int, errorMessage string) {
	c.JSON(status, APIResponse{Result: false, Error: errorMessage})
}
