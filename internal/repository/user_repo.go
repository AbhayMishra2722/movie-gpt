package repository

import (
	"context"

	"moviegpt/internal/database"
	"moviegpt/internal/models"

	"go.mongodb.org/mongo-driver/bson"
)

func AddToWatchlist(username string, movie models.Movie) error {
	collection := database.DB.Database("moviegpt").Collection("users")

	_, err := collection.UpdateOne(
		context.Background(),
		bson.M{"username": username},
		bson.M{"$push": bson.M{"watchlist": movie}},
	)

	return err
}
