package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Movie struct {
	ID    primitive.ObjectID `bson:"_id,omitempty"`
	Title string             `bson:"title"`
}

type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	Username  string             `bson:"username"`
	Watchlist []Movie            `bson:"watchlist"`
}