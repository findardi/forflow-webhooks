package message

import (
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"
)

type CreateMessage struct {
	ApplicationID string          `json:"-"`
	EnvironmentID pgtype.UUID     `json:"-"`
	Payload       json.RawMessage `json:"payload"`
}
