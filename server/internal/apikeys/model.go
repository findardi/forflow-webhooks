package apikeys

import "github.com/findardi/forflow-webhooks/server/db/store/sqlc"

type Create struct {
	EnvironmentID string `json:"environment_id"`
	Name          string `json:"name"`
	ExpiredIn     string `json:"expired_in"`
}

type CreateResponse struct {
	sqlc.CreateApiKeyRow
	Key string `json:"key"`
}
