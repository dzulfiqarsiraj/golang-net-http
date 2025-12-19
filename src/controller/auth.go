package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net-http/src/model"
	"net-http/src/utils"
	"net/http"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func Register(w http.ResponseWriter, r *http.Request) {
	collection := utils.DB.Collection("users")
	// parse JSON ke struct
	var user model.User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		utils.RespHelper(w, http.StatusBadRequest, utils.Response{
			Success: false,
			Message: "JSON invalid",
		})
		return
	}

	newPassword, err := utils.HashPassword(user.Password, utils.DefaultParams)
	if err != nil {
		utils.RespHelper(w, http.StatusInternalServerError, utils.Response{
			Success: false,
			Message: fmt.Sprintf("%v", err.Error()),
		})
		return
	}

	user.Password = newPassword

	// Simpan ke MongoDB
	result, err := collection.InsertOne(context.TODO(), user)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			utils.RespHelper(w, http.StatusInternalServerError, utils.Response{
				Success: false,
				Message: "Username or email already exist",
			})
			return
		}

		utils.RespHelper(w, http.StatusInternalServerError, utils.Response{
			Success: false,
			Message: fmt.Sprintf("%v", err.Error()),
		})
		return
	}

	oid, ok := result.InsertedID.(bson.ObjectID)
	user.IsActive = false
	if !ok {
		utils.RespHelper(w, http.StatusInternalServerError, utils.Response{
			Success: false,
			Message: "Invalid inserted ID type",
		})
		return
	}

	user.ID = bson.ObjectID(oid)
	utils.RespHelper(w, http.StatusCreated, utils.Response{
		Success: true,
		Message: "Register successfully",
	})
}

func Login(w http.ResponseWriter, r *http.Request) {
	collection := utils.DB.Collection("users")
	body, err := io.ReadAll(r.Body)
	if err != nil {
		utils.RespHelper(w, http.StatusBadRequest, utils.Response{
			Success: false,
			Message: "Failed reading body",
		})
		return
	}
	defer r.Body.Close()

	var creds Credentials
	if err := json.Unmarshal(body, &creds); err != nil {
		utils.RespHelper(w, http.StatusBadRequest, utils.Response{
			Success: false,
			Message: "Failed parsing JSON",
		})
		return
	}

	username := creds.Username
	password := creds.Password

	filter := bson.D{{Key: "username", Value: username}}

	var user model.User
	err = collection.FindOne(context.TODO(), filter).Decode(&user)
	if err != nil {
		utils.RespHelper(w, http.StatusNotFound, utils.Response{
			Success: false,
			Message: "Cannot find the data",
		})
		return
	}

	// Verifikasi password

	match, err := utils.VerifyPassword(password, user.Password)

	if err != nil {
		utils.RespHelper(w, http.StatusBadRequest, utils.Response{
			Success: false,
			Message: fmt.Sprintf("%v", err.Error()),
		})
		return
	}

	if !match {
		utils.RespHelper(w, http.StatusUnauthorized, utils.Response{
			Success: false,
			Message: "Password or username doesn't match",
		})
	} else {
		token, err := utils.GenerateJWT(user.ID.Hex())
		if err != nil {
			utils.RespHelper(w, http.StatusInternalServerError, utils.Response{
				Success: false,
				Message: fmt.Sprintf("%v", err.Error()),
			})
		}
		utils.RespHelper(w, http.StatusOK, utils.Response{
			Success: true,
			Message: "Login successfully",
			Data: map[string]string{
				"token": token,
			},
		})
	}
}
