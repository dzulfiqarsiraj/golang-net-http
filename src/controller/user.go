package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net-http/src/model"
	"net-http/src/utils"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// func GetUsers(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")

// 	result, err := json.Marshal(data)

// 	if err != nil {
// 		http.Error(w, err.Error(), http.StatusInternalServerError)
// 		return
// 	}

// 	w.Write(result)
// }

// func GetUser(w http.ResponseWriter, r *http.Request) {
// 	w.Header().Set("Content-Type", "application/json")

// 	var result []byte
// 	var err error

// 	id := chi.URLParam(r, "id")
// 	for _, each := range data {
// 		if id == each.ID {
// 			result, err = json.Marshal(each)
// 			if err != nil {
// 				http.Error(w, err.Error(), http.StatusInternalServerError)
// 				return
// 			}
// 			w.Write(result)
// 			return
// 		}
// 	}
// 	http.Error(w, "User not found", http.StatusNotFound)
// }

func CreateUser(w http.ResponseWriter, r *http.Request) {
	collection := utils.DB.Collection("users")
	// parse JSON ke struct
	var user model.User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "JSON tidak valid", http.StatusBadRequest)
		return
	}

	newPassword, err := utils.HashPassword(user.Password, utils.DefaultParams)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		http.Error(w, fmt.Sprintf("%v", err.Error()), http.StatusInternalServerError)
		return
	}

	user.Password = newPassword

	// Simpan ke MongoDB
	result, err := collection.InsertOne(context.TODO(), user)
	if err != nil {
		log.Printf("Error inserting user: %v", err)
		http.Error(w, fmt.Sprintf("%v", err.Error()), http.StatusInternalServerError)
		return
	}

	oid, ok := result.InsertedID.(bson.ObjectID)
	if !ok {
		http.Error(w, "Invalid inserted ID type", http.StatusInternalServerError)
		return
	}

	user.ID = bson.ObjectID(oid)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func ReadUsers(w http.ResponseWriter, r *http.Request) {
	collection := utils.DB.Collection("users")
	filter := bson.D{}

	cursor, err := collection.Find(context.TODO(), filter)
	if err != nil {
		log.Printf("Error reading users: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	defer cursor.Close(context.TODO())

	// Decode all documents into a slice
	var users []model.User
	if err = cursor.All(context.TODO(), &users); err != nil {
		log.Printf("Error decoding users: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Marshal to JSON
	jsonData, err := json.Marshal(users)
	if err != nil {
		log.Printf("Error marshaling users to JSON: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Set header and write response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

func ReadUser(w http.ResponseWriter, r *http.Request) {
	collection := utils.DB.Collection("users")
	idStr := chi.URLParam(r, "id")

	// konversi idStr ke bson.ObjectId
	objectId, err := bson.ObjectIDFromHex(idStr)
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	filter := bson.D{{Key: "_id", Value: objectId}}

	var user model.User
	err = collection.FindOne(context.TODO(), filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			http.Error(w, "No documents found", http.StatusNotFound)
		} else {
			panic(err)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}

func ReadUserProfile(w http.ResponseWriter, r *http.Request) {
	// Ambil token dari header
	tokenStr, err := utils.ExtractToken(r)
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Verifikasi token
	token, err := utils.VerifyToken(tokenStr)
	if err != nil {
		http.Error(w, "Invalid token: "+err.Error(), http.StatusUnauthorized)
		return
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		http.Error(w, "Invalid token claims", http.StatusUnauthorized)
		return
	}

	userID, ok := claims["_id"].(string)
	if !ok {
		http.Error(w, "User ID not found in token", http.StatusUnauthorized)
		return
	}

	collection := utils.DB.Collection("users")
	objectId, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		http.Error(w, "Invalid user ID format in token", http.StatusInternalServerError)
		return
	}

	filter := bson.D{{Key: "_id", Value: objectId}}

	var user model.User
	err = collection.FindOne(context.TODO(), filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			http.Error(w, "No documents found", http.StatusNotFound)
		} else {
			panic(err)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}
