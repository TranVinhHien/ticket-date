//go:build integration

package integration

import (
	"time"

	"github.com/TranVinhHien/ticket-date/be/event-service/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	seededAdminID         = uuid.MustParse("11111111-1111-1111-1111-111111111111")
	seededOrganizerID     = uuid.MustParse("22222222-2222-2222-2222-222222222221")
	seededVenueID         = uuid.MustParse("33333333-3333-3333-3333-333333333331")
	seededEventID         = uuid.MustParse("44444444-4444-4444-4444-444444444441")
	seededEventSlug       = "seeded-music-festival"
	seededTicketTypeVIPID = uuid.MustParse("55555555-5555-5555-5555-555555555551")
	seededTicketTypeGAID  = uuid.MustParse("55555555-5555-5555-5555-555555555552")
)

func seedTestData(db *gorm.DB) error {
	descOrg := "Seeded organizer for integration tests"
	addrOrg := "100 Nguyen Hue, District 1"
	organizer := models.Organizer{
		ID:               seededOrganizerID,
		OrganizationName: "Seeded Organizer Corp",
		Description:      &descOrg,
		Address:          &addrOrg,
		Status:           models.OrganizerStatusActive,
		CreatedBy:        &seededAdminID,
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&organizer).Error; err != nil {
		return err
	}

	city := "Ho Chi Minh City"
	venue := models.Venue{
		ID:          seededVenueID,
		OrganizerID: seededOrganizerID,
		Name:        "Seeded Convention Center",
		Address:     "799 Nguyen Van Linh, District 7",
		City:        &city,
		Country:     "Vietnam",
		Capacity:    10000,
		Status:      models.VenueStatusActive,
		CreatedBy:   &seededAdminID,
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&venue).Error; err != nil {
		return err
	}

	now := time.Now().UTC()
	descEvent := "Seeded published event for read/query integration tests"
	event := models.Event{
		ID:          seededEventID,
		OrganizerID: seededOrganizerID,
		VenueID:     seededVenueID,
		Name:        "Seeded Music Festival",
		Slug:        seededEventSlug,
		Description: &descEvent,
		StartAt:     now.Add(72 * time.Hour),
		EndAt:       now.Add(76 * time.Hour),
		Status:      models.EventStatusPublished,
		CreatedBy:   &seededAdminID,
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&event).Error; err != nil {
		return err
	}

	ticketTypes := []models.TicketType{
		{
			ID:          seededTicketTypeVIPID,
			EventID:     seededEventID,
			SKU:         "SEED-VIP-001",
			Name:        "Seeded VIP",
			Price:       1500000,
			Currency:    "VND",
			MaxPerOrder: 4,
			SaleStartAt: now.Add(-1 * time.Hour),
			SaleEndAt:   now.Add(48 * time.Hour),
			Status:      models.TicketTypeStatusActive,
			CreatedBy:   &seededAdminID,
		},
		{
			ID:          seededTicketTypeGAID,
			EventID:     seededEventID,
			SKU:         "SEED-GA-001",
			Name:        "Seeded General Admission",
			Price:       500000,
			Currency:    "VND",
			MaxPerOrder: 6,
			SaleStartAt: now.Add(-1 * time.Hour),
			SaleEndAt:   now.Add(48 * time.Hour),
			Status:      models.TicketTypeStatusActive,
			CreatedBy:   &seededAdminID,
		},
	}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&ticketTypes).Error; err != nil {
		return err
	}

	return nil
}
