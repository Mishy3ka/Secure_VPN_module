package handlers

import (
	"fmt"
	"net/http"
	"time"
	"context"
	"encoding/json"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
	"secure_module/models"
	"secure_module/database"
	"secure_module/config"
)



//фнукиця проверки логина и пароля и выдача токена
func CheckLoginHandler(w http.ResponseWriter, r *http.Request){

	admin := models.Admin{}
	err := json.NewDecoder(r.Body).Decode(&admin)
	if err != nil {
		fmt.Println("Error to encode:", err)
	}

	var admin_id int
	var password_hash string

	err = database.Conn.QueryRow(context.Background(), "SELECT id, password_hash FROM admins WHERE username = $1", admin.Username).Scan(&admin_id, &password_hash)
	
	if err == pgx.ErrNoRows{
		http.Error(w, "Wrong login or password", http.StatusUnauthorized)
		return
	}

	if err != nil {
		fmt.Println("Error to get data from db:", err)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(password_hash), []byte(admin.Password))
	if err != nil {
		http.Error(w, "Wrong login or password", http.StatusUnauthorized)
		return
	}

	key := []byte(config.SecretKey)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"username": admin.Username,
		"exp": time.Now().Add(time.Hour * 5).Unix(),
	})

	tokenString, err := token.SignedString(key)
	if err != nil {
		fmt.Println("Error to create token:", err)
		fmt.Fprint(w, "Error with token")
		return
	}

	t1 := models.ResponseToken{Token: tokenString}

	w.Header().Set("Content-type", "application/json")
	err = json.NewEncoder(w).Encode(t1)
	if err != nil {
		fmt.Println("Error to encode token:", err)
		return
	}
	fmt.Printf("Token was sent for user:%s\n", admin.Username)

	database.LogEvent(1, "login", fmt.Sprintf("Admin logged in: %s", admin.Username))

}