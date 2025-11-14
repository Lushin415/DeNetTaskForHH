package postgres

import (
	"DeNetTaskForHH/internal/db"
	"DeNetTaskForHH/internal/models"
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	queries *db.Queries
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		queries: db.New(pool),
	}
}

func (r *UserRepository) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	dbUser, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toModelUser(dbUser), nil
}

func (r *UserRepository) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	dbUser, err := r.queries.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	return toModelUser(dbUser), nil
}

func (r *UserRepository) GetUsersByBalance(ctx context.Context, limit int) ([]models.User, error) {
	dbUsers, err := r.queries.GetUsersByBalance(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	return toModelUsers(dbUsers), nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, user *models.User) error {
	params := db.UpdateUserParams{
		ID:             user.ID,
		Username:       user.Username,
		Email:          toNullString(user.Email),
		Balance:        int32(user.Balance),
		Level:          int32(user.Level),
		Experience:     int32(user.Experience),
		ReferrerID:     toNullString(user.ReferrerID),
		TasksCompleted: int32(user.TasksCompleted),
	}
	return r.queries.UpdateUser(ctx, params)
}

func (r *UserRepository) CreateUser(ctx context.Context, user *models.User) error {
	params := db.CreateUserParams{
		ID:             user.ID,
		Username:       user.Username,
		Email:          toNullString(user.Email),
		Balance:        int32(user.Balance),
		Level:          int32(user.Level),
		Experience:     int32(user.Experience),
		ReferrerID:     toNullString(user.ReferrerID),
		TasksCompleted: int32(user.TasksCompleted),
	}
	return r.queries.CreateUser(ctx, params)
}

func (r *UserRepository) UserExists(ctx context.Context, id string) (bool, error) {
	return r.queries.UserExists(ctx, id)
}

func (r *UserRepository) UsernameExists(ctx context.Context, username string) (bool, error) {
	return r.queries.UsernameExists(ctx, username)
}

// Вспомогательные функции для преобразования

func toModelUser(dbUser db.User) *models.User {
	user := &models.User{
		ID:             dbUser.ID,
		Username:       dbUser.Username,
		Balance:        int(dbUser.Balance),
		Level:          int(dbUser.Level),
		Experience:     int(dbUser.Experience),
		TasksCompleted: int(dbUser.TasksCompleted),
		CreatedAt:      dbUser.CreatedAt.Time,
		UpdatedAt:      dbUser.UpdatedAt.Time,
	}

	if dbUser.Email.Valid {
		user.Email = dbUser.Email.String
	}
	if dbUser.ReferrerID.Valid {
		user.ReferrerID = dbUser.ReferrerID.String
	}
	if dbUser.LastActive.Valid {
		user.LastActive = dbUser.LastActive.Time
	}

	return user
}

func toModelUsers(dbUsers []db.User) []models.User {
	users := make([]models.User, len(dbUsers))
	for i, dbUser := range dbUsers {
		users[i] = *toModelUser(dbUser)
	}
	return users
}

func toNullString(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: s, Valid: true}
}
