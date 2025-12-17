package model

import "go.mongodb.org/mongo-driver/v2/bson"

type User struct {
	ID       bson.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Password string        `bson:"password" json:"password"`
	Username string        `bson:"username" json:"username"`
	Email    string        `bson:"email" json:"email"`
	IsActive bool          `bson:"is_active" json:"is_active"`
}
