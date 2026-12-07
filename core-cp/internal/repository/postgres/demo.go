package postgres

import (
	"os"

	"github.com/elskow/codepair/core-cp/internal/domain"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

const demoRoomToken = "demo-room-token"

func SeedDemo(db *gorm.DB, enabled bool) error {
	if !enabled {
		return nil
	}

	var interviewer domain.User
	email := os.Getenv("BOOTSTRAP_ADMIN_EMAIL")
	query := db.Where("role IN ?", []string{"lead", "admin"})
	if email != "" {
		query = db.Where("email = ?", email)
	}
	if err := query.First(&interviewer).Error; err != nil {
		return nil
	}

	id := uuid.MustParse(domain.DemoRoomID)
	var count int64
	if err := db.Model(&domain.Room{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		if err := db.
			Model(&domain.Room{}).
			Where("id = ?", id).
			Update("is_active", true).Error; err != nil {
			return err
		}
		return db.Where("id <> ?", id).Delete(&domain.Room{}).Error
	}

	room := domain.Room{
		ID:             id,
		InterviewerID:  interviewer.ID,
		CandidateName:  "Demo Candidate",
		Token:          demoRoomToken,
		IsActive:       true,
		Duration:       60,
		TechnicalStack: pq.StringArray{"Go", "React", "WebRTC"},
		Description:    "Pre-seeded interview room for exploring CodePair.",
		Notes: `## Demo interview

**Candidate:** Demo Candidate

### Agenda
- Warm-up: Two Sum
- Go concurrency: worker pool
- React: controlled inputs

### Notes
- Ask for trade-offs before code.
- Check tests and error handling.
`,
	}
	if err := db.Omit("Interviewer").Create(&room).Error; err != nil {
		return err
	}
	return db.Where("id <> ?", id).Delete(&domain.Room{}).Error
}
