package controllers

import (
	"database/sql"
	"net/http"
	"time"
	"todoapi/internal/config"
	"todoapi/internal/models"
	"todoapi/internal/response"
	"todoapi/internal/storage"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

func GenerateJWT(userID uint) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 72).Unix(), // токен живой 72 часа
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(config.JwtKey)
}

func Signup(c *gin.Context) {
	var input models.User
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	// хэшируем пароль
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to hash password")
		return
	}

	// Проверяем уникальность username
	var existingID int
	row := storage.DB.QueryRow("SELECT id FROM users WHERE username = ?", input.Username).Scan(&existingID)
	if row != sql.ErrNoRows {
		response.Error(c, http.StatusBadRequest, "username already taken")
		return
	}

	res, err := storage.DB.Exec("INSERT INTO users (username, password) VALUES (?, ?)", input.Username, string(hashedPassword))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	id, _ := res.LastInsertId()
	input.ID = uint(id)
	input.Password = ""

	response.Succes(c, input)
}

func Login(c *gin.Context) {
	var input models.User
	if err := c.ShouldBindJSON(&input); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
	}

	var user models.User
	var hashedPassword string
	// Получаем пользователя из БД
	err := storage.DB.QueryRow("SELECT id, password FROM users WHERE username = ?", input.Username).Scan(&user.ID, &hashedPassword)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, "nvalid username or password")
		return
	}

	// Проверяем пароль
	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(input.Password)); err != nil {
		response.Error(c, http.StatusUnauthorized, "invalid username or password")
		return
	}

	// Генерируем JWT
	token, err := GenerateJWT(user.ID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "failed to generate token")
		return
	}

	response.Succes(c, gin.H{"token": token})
}
