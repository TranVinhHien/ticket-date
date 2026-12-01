//go:build integration

package integration

import (
	"github.com/TranVinhHien/ticket-date/be/user-service/internal/models"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	seededUserID       = uuid.MustParse("11111111-1111-1111-1111-111111111112")
	seededUserEmail    = "seeded-user@example.com"
	seededUserPassword = "SeededPassword123!"
)

func seedTestData(db *gorm.DB) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(seededUserPassword), bcrypt.MinCost)
	if err != nil {
		return err
	}

	user := models.UserCredential{
		ID:           seededUserID,
		Email:        seededUserEmail,
		PasswordHash: string(hash),
		Provider:     models.AuthProviderLocal,
		IsActive:     true,
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&user).Error; err != nil {
		return err
	}

	fullName := "Seeded Integration User"
	profile := models.UserProfile{
		UserID:   seededUserID,
		FullName: &fullName,
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&profile).Error; err != nil {
		return err
	}

	role := models.UserRole{
		ID:     uuid.MustParse("11111111-1111-1111-1111-111111111113"),
		UserID: seededUserID,
		Role:   "user",
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&role).Error; err != nil {
		return err
	}

	return nil
}
