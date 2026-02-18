package repositories

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github/be2bag/leave-management-system/internal/core/domain"
	"github/be2bag/leave-management-system/internal/core/ports"
	"github/be2bag/leave-management-system/internal/infrastructure/database"
)

const userCollection = "users"

type userRepository struct {
	db *database.MongoDB
}

func NewUserRepository(db *database.MongoDB) ports.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	coll := r.db.Database.Collection(userCollection)
	_, err := coll.InsertOne(ctx, user)

	return err
}

func (r *userRepository) FindByUsername(ctx context.Context, username string) (*domain.User, error) {
	coll := r.db.Database.Collection(userCollection)

	var user domain.User

	filter := bson.M{"username": username}

	err := coll.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, domain.ErrUserNotFound
		}

		return nil, err
	}

	return &user, nil
}
