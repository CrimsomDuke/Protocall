package calls

import "time"

type Call struct {
	ID                 int64               `json:"id";gorm:"primaryKey;autoIncrement"`
	StartedAt          time.Time           `json:"started_at";gorm:"autoCreateTime"`
	EndedAt            *time.Time          `json:"ended_at";gorm:"autoUpdateTime"`
	CallParticipations []CallParticipation `json:"call_participations";gorm:"foreignKey:CallID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
