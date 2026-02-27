package collection

import (
	entities "7solution/internal/core/entities/db"
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type UserCollection interface {
	Create(ctx context.Context, user entities.User) (string, error)
	FindOne(ctx context.Context, objID primitive.ObjectID) (entities.User, error)
	FindAll(ctx context.Context) []entities.User
	DeleteOne(ctx context.Context, id string) error
	Update(ctx context.Context, user entities.User) error
	Count(ctx context.Context) (int64, error)
}

type user struct {
	mongoCol *mongo.Collection
}

func NewUser(col *mongo.Collection) *user {
	return &user{mongoCol: col}
}

func (c *user) Create(ctx context.Context, user entities.User) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	user.Password = string(hash)

	res, err := c.mongoCol.InsertOne(ctx, user)
	if err != nil {
		return "", err
	}

	return res.InsertedID.(primitive.ObjectID).Hex(), nil
}

func (c *user) FindOne(ctx context.Context, objID primitive.ObjectID) (entities.User, error) {
	var user entities.User

	err := c.mongoCol.
		FindOne(ctx, bson.M{"_id": objID}).
		Decode(&user)

	if err != nil {
		return entities.User{}, err
	}

	return user, nil
}

func (c *user) FindAll(ctx context.Context) []entities.User {
	cursor, err := c.mongoCol.Find(ctx, bson.M{})
	if err != nil {
		return []entities.User{}
	}
	defer cursor.Close(ctx)

	var users []entities.User
	err = cursor.All(ctx, &users)
	if err != nil {
		return []entities.User{}
	}

	return users
}

func (c *user) DeleteOne(ctx context.Context, id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	res, err := c.mongoCol.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return err
	}

	if res.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

func (c *user) Update(ctx context.Context, user entities.User) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hash)

	res, err := c.mongoCol.ReplaceOne(
		ctx,
		bson.M{"_id": user.ID},
		user,
	)
	if err != nil {
		return err
	}

	if res.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}

	return nil
}

func (c *user) Count(ctx context.Context) (int64, error) {
	count, err := c.mongoCol.CountDocuments(ctx, bson.M{})
	if err != nil {
		return 0, err
	}
	return count, nil
}
