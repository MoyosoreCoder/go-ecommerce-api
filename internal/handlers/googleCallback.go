package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/MoyosoreCoder/go-ecommerce-api/internal/models"
	"github.com/MoyosoreCoder/go-ecommerce-api/internal/repository"
	"github.com/MoyosoreCoder/go-ecommerce-api/internal/services"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GoogleCallbackHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//import service for google login set up
		conf := services.GetOauthConfig()

		//get the code from login handler
		code := r.URL.Query().Get(("code"))

		//tok exchange for google handshake and confrimation
		tok, err := conf.Exchange(r.Context(), code)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		client := conf.Client(r.Context(), tok)
		_ = client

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
		// use the models to decode request body
		var user models.GoogleUser

		//decode the get request response for user's profile endpoint
		err = json.NewDecoder(resp.Body).Decode(&user)
		if err != nil {
			http.Error(w, "Failed to decode Google user's profile ", http.StatusInternalServerError)
			return 
		}
		//instead of using fmt.println name, id , email
		//save user to database from repository
		databaseID, err := repository.SaveGoogleUser(r.Context(), pool, user)

		if err != nil {
			http.Error(w, "Failed to save google user to database", http.StatusInternalServerError)
		}

		//after saving to database, we now have JWT confirmation,
		// jwt allow users to keep log in without series of authorization attempt
		services.GenerateJWT(databaseID)

	}
}