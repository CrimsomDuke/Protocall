package calls

import (
	"time"

	"crimsomlabs.com/protocall_server/src/utils"
	"gorm.io/gorm"
)

type Call struct {
	ID                 int64               `json:"id";gorm:"primaryKey;autoIncrement"`
	Code               string              `json:"code" gorm:"uniqueIndex;size:12;not null"`
	StartedAt          time.Time           `json:"started_at";gorm:"autoCreateTime"`
	EndedAt            *time.Time          `json:"ended_at";gorm:"autoUpdateTime"`
	CallParticipations []CallParticipation `json:"call_participations";gorm:"foreignKey:CallID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	CreatorName        string              `json:"creator_name"`
}

func (c *Call) BeforeCreate(tx *gorm.DB) (err error) {
	// Generate an 8-character unique code
	code, err := utils.GenerateCallCode(8)
	if err != nil {
		return err
	}
	c.Code = code
	return nil
}
