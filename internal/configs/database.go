package configs

import (
	"errors"
	"football-team-manager/internal/lib"
	"football-team-manager/internal/models"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Initialize(db *gorm.DB) error {
	errMigrate := DB.AutoMigrate(
		//&models.User{},
		//&models.Team{},
		//&models.TeamPlayer{},
		&models.Match{},
		&models.MatchEvent{},
	)
	if errMigrate != nil {
		log.Println("Error auto migrate", errMigrate.Error())
		return errMigrate
	} else {
		log.Println("Successfully migrated")
	}

	var user models.User

	isNeedAutoMigrate := false

	err := db.Where("role = ?", models.AdminRole).First(&user).Error
	if err == nil {
		log.Println("Admin already exists → skipping migration & seeding")
		return nil
	}

	log.Println(err.Error())

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "42P01" {
		isNeedAutoMigrate = true
	}

	if isNeedAutoMigrate {
		errMigrate := DB.AutoMigrate(
			&models.User{},
			&models.Team{},
			&models.TeamPlayer{},
			&models.Match{},
			&models.MatchEvent{},
		)
		if errMigrate != nil {
			log.Println("Error auto migrate", errMigrate.Error())
			return errMigrate
		} else {
			log.Println("Successfully migrated")
		}

		admin := &models.User{
			ID:           uuid.New(),
			Name:         "Admin",
			EmailAddress: "admin@footballmanager.com",
			Password:     lib.HashAndSalt("admin"),
			Role:         models.AdminRole,
			BasicDate: models.BasicDate{
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		}
		if errSeed := db.Create(&admin).Error; errSeed != nil {
			return errSeed
		}
	}

	return nil
}

func Connect(dbUrl string) {
	var err error

	DB, err = gorm.Open(postgres.Open(dbUrl), &gorm.Config{})
	if err != nil {
		log.Println("Failed to connect to database!")
	}

	sqlDB, _ := DB.DB()
	err = sqlDB.Ping()
	if err != nil {
		log.Fatal("Database not reachable:", err)
	}

	// Command below code if no changes in the models
	err = Initialize(DB)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Successfully connected to database!")
}

func GetDB() *gorm.DB {
	return DB
}
