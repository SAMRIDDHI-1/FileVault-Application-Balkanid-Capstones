package services

import (
	"database/sql"
	"encoding/json"
	"filevault/internal/models"

	"github.com/lib/pq"
)

type AuditService struct {
	db *sql.DB
}

func NewAuditService(db *sql.DB) *AuditService {
	return &AuditService{db: db}
}

// LogAction logs an audit action
func (s *AuditService) LogAction(userID, action, resourceType, resourceID string, details map[string]interface{}, ipAddress, userAgent string) error {
	var detailsJSON []byte
	if details != nil {
		var err error
		detailsJSON, err = json.Marshal(details)
		if err != nil {
			return err
		}
	}

	query := `
		INSERT INTO audit_logs (user_id, action, resource_type, resource_id, details, ip_address, user_agent) 
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	
	var userIDPtr *string
	if userID != "" {
		userIDPtr = &userID
	}

	var resourceIDPtr *string
	if resourceID != "" {
		resourceIDPtr = &resourceID
	}

	var ipPtr *string
	if ipAddress != "" {
		ipPtr = &ipAddress
	}

	var uaPtr *string
	if userAgent != "" {
		uaPtr = &userAgent
	}

	_, err := s.db.Exec(query, userIDPtr, action, resourceType, resourceIDPtr, detailsJSON, ipPtr, uaPtr)
	return err
}

// GetAuditLogs retrieves audit logs
func (s *AuditService) GetAuditLogs(userID string, limit, offset int) ([]*models.AuditLog, error) {
	query := `
		SELECT id, user_id, action, resource_type, resource_id, details, ip_address, user_agent, created_at 
		FROM audit_logs 
	`
	
	var args []interface{}
	if userID != "" {
		query += " WHERE user_id = $1"
		args = append(args, userID)
		query += " ORDER BY created_at DESC LIMIT $2 OFFSET $3"
		args = append(args, limit, offset)
	} else {
		query += " ORDER BY created_at DESC LIMIT $1 OFFSET $2"
		args = append(args, limit, offset)
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*models.AuditLog
	for rows.Next() {
		log := &models.AuditLog{}
		var detailsJSON []byte
		
		err := rows.Scan(
			&log.ID, &log.UserID, &log.Action, &log.ResourceType, &log.ResourceID,
			&detailsJSON, &log.IPAddress, &log.UserAgent, &log.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if len(detailsJSON) > 0 {
			err = json.Unmarshal(detailsJSON, &log.Details)
			if err != nil {
				return nil, err
			}
		}

		logs = append(logs, log)
	}

	return logs, nil
}