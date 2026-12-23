package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/MoyosoreCoder/go-ecommerce-api/internal/models"
	"github.com/MoyosoreCoder/go-ecommerce-api/internal/repository"
	"github.com/MoyosoreCoder/go-ecommerce-api/internal/services"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5"
	"errors"
	"fmt"
)

func GoogleCallbackHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//import service for google login set up
		conf := services.GetOauthConfig()

		//get the code from login handler
		code := r.URL.Query().Get(("code"))

		if code == "" {
			http.Error(w, "Authorisation code is missing", http.StatusBadRequest)
			return
		}

		//tok exchange for google handshake and confrimation
		tok, err := conf.Exchange(r.Context(), code)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		client := conf.Client(r.Context(), tok)

		// user's profile
		resp, err := client.Get("https://openidconnect.googleapis.com/v1/userinfo")

		if err != nil {
			http.Error(w, "Failed to retrieve user's profile", http.StatusInternalServerError)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			http.Error(w, "Google returned unsuccessful response", http.StatusInternalServerError)
			return
		}
		// google user model
		var user models.GoogleUser

		//decode the get request response for user's profile endpoint
		err = json.NewDecoder(resp.Body).Decode(&user)
		if err != nil {
			http.Error(w, "Failed to decode Google user's profile ", http.StatusInternalServerError)
			return
		}

		//check if user already exist in the database
		databaseID, err := repository.GetGoogleById(r.Context(), pool, user.ID)
		fmt.Println("Database ID:", databaseID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				// if user does not exist, save the google user once
				databaseID, err = repository.SaveGoogleUser(r.Context(), pool, user)
				if err != nil {
					http.Error(w, "Failed to save google user to database", http.StatusInternalServerError)
					return
				} 
			} else {
				http.Error(w, "failed to retrieve google user from database", http.StatusInternalServerError)
				return
			}
		}
		jwtToken, err := services.GenerateJWT(databaseID)
		if err != nil {
			http.Error(w, "Failed to generate JWT token", http.StatusInternalServerError)
			return
		}
		// http response to get the token
		w.Header().Set("Content-Type", "application/json")
		googleJwtLoginResponse := map[string]interface{}{
			"message": "Login successful",
			"token":   jwtToken,
			"user_id": databaseID,
		}
		json.NewEncoder(w).Encode(googleJwtLoginResponse)
	}
		
}