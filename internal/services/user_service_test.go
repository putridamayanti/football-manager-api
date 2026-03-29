package services_test

import (
	"context"
	"football-team-manager/internal/dtos"
	"football-team-manager/internal/models"
	"football-team-manager/internal/repositories"
	"football-team-manager/internal/services"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func GetDB() (*gorm.DB, sqlmock.Sqlmock, func(), error) {
	mockDb, mock, err := sqlmock.New()
	if err != nil {
		return nil, nil, nil, err
	}

	dialector := postgres.New(postgres.Config{
		Conn:       mockDb,
		DriverName: "postgres",
	})
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		mockDb.Close()
		return nil, nil, nil, err
	}

	return db, mock, func() { mockDb.Close() }, nil
}

func TestUserService_FindAll(t *testing.T) {
	db, mock, cleanup, err := GetDB()
	assert.NoError(t, err)
	defer cleanup()

	repo := repositories.NewUserRepository(db)
	service := services.NewUserService(*repo)

	expectedUser := models.User{
		ID:           uuid.New(),
		Name:         "John Doe",
		EmailAddress: "john@example.com",
		Role:         models.PlayerRole,
		BasicDate: models.BasicDate{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			DeletedAt: nil,
		},
	}

	rows := sqlmock.NewRows([]string{"id", "name", "email_address", "role", "created_at", "updated_at", "deleted_at"}).
		AddRow(expectedUser.ID, expectedUser.Name, expectedUser.EmailAddress, expectedUser.Role, expectedUser.CreatedAt, expectedUser.UpdatedAt, expectedUser.DeletedAt)
	mock.ExpectQuery(`SELECT \* FROM "users" WHERE.*`).WillReturnRows(rows)

	users, err := service.FindAll(context.Background())

	assert.NoError(t, err)
	assert.NotNil(t, len(users))
	assert.Equal(t, 1, len(users))
	assert.Equal(t, expectedUser.Name, users[0].Name)
	assert.Equal(t, expectedUser.EmailAddress, users[0].EmailAddress)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

func TestUserService_FindByID(t *testing.T) {
	db, mock, cleanup, err := GetDB()
	assert.NoError(t, err)
	defer cleanup()

	repo := repositories.NewUserRepository(db)
	service := services.NewUserService(*repo)

	testID := uuid.New()
	expectedUser := models.User{
		ID:           testID,
		Name:         "John Doe",
		EmailAddress: "john@example.com",
		Role:         models.PlayerRole,
		BasicDate: models.BasicDate{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			DeletedAt: nil,
		},
	}

	rows := sqlmock.NewRows([]string{"id", "name", "email_address", "role", "created_at", "updated_at", "deleted_at"}).
		AddRow(expectedUser.ID, expectedUser.Name, expectedUser.EmailAddress, expectedUser.Role, expectedUser.CreatedAt, expectedUser.UpdatedAt, expectedUser.DeletedAt)
	mock.ExpectQuery(`SELECT \* FROM "users" WHERE.*`).WillReturnRows(rows)

	user, err := service.FindByID(context.Background(), testID.String())

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, expectedUser.ID, user.ID)
	assert.Equal(t, expectedUser.Name, user.Name)
	assert.Equal(t, expectedUser.EmailAddress, user.EmailAddress)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

func TestUserService_Create(t *testing.T) {
	db, mock, cleanup, err := GetDB()
	assert.NoError(t, err)
	defer cleanup()

	repo := repositories.NewUserRepository(db)
	service := services.NewUserService(*repo)

	testID := uuid.New()
	expectedUser := models.User{
		ID:           testID,
		Name:         "John Doe",
		EmailAddress: "john@example.com",
		Role:         models.PlayerRole,
		BasicDate: models.BasicDate{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			DeletedAt: nil,
		},
	}

	requestUser := dtos.UserRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "johndoe",
	}

	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "users"`).
		WithArgs(
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	res, err := service.Create(context.Background(), requestUser)

	assert.NoError(t, err)
	if res != nil {
		assert.Equal(t, expectedUser.Name, res.Name)
		assert.Equal(t, expectedUser.EmailAddress, res.EmailAddress)
	}

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

func TestUserService_Update(t *testing.T) {
	db, mock, cleanup, err := GetDB()
	assert.NoError(t, err)
	defer cleanup()

	repo := repositories.NewUserRepository(db)
	service := services.NewUserService(*repo)

	testID := uuid.New()
	updateUser := models.User{
		ID:           testID,
		Name:         "John Updated",
		EmailAddress: "john.updated@example.com",
		Role:         models.PlayerRole,
		BasicDate: models.BasicDate{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE "users"`).
		WithArgs(
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	res, err := service.Update(context.Background(), updateUser)

	assert.NoError(t, err)
	if res.ID != uuid.Nil {
		assert.Equal(t, updateUser.Name, res.Name)
	}

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

func TestUserService_Delete(t *testing.T) {
	db, mock, cleanup, err := GetDB()
	assert.NoError(t, err)
	defer cleanup()

	repo := repositories.NewUserRepository(db)
	service := services.NewUserService(*repo)

	testID := uuid.New()

	rows := sqlmock.NewRows([]string{"id", "name", "email_address", "role", "created_at", "updated_at", "deleted_at"}).
		AddRow(testID, "John Doe", "john@example.com", models.PlayerRole, time.Now(), time.Now(), nil)
	mock.ExpectQuery(`SELECT \* FROM "users" WHERE.*`).WillReturnRows(rows)

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE "users"`).
		WithArgs(
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = service.Delete(context.Background(), testID.String())

	assert.NoError(t, err)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}
