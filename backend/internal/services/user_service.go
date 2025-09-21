package services

import (
	"database/sql"
	"errors"
	"filevault/internal/config"
	"filevault/internal/models"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	db *sql.DB
}

func NewUserService(db *sql.DB) *UserService {
	return &UserService{db: db}
}

// CreateAdminUser creates the admin user if it doesn't exist
func (s *UserService) CreateAdminUser(cfg *config.Config) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO users (email, password_hash, name, role, storage_quota) 
		VALUES ($1, $2, $3, 'admin', $4) 
		ON CONFLICT (email) DO NOTHING
	`
	
	_, err = s.db.Exec(query, cfg.AdminEmail, string(hashedPassword), cfg.AdminName, int64(107374182400)) // 100GB
	return err
}

// Register creates a new user
func (s *UserService) Register(input *models.RegisterInput, defaultQuota int64) (*models.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &models.User{}
	query := `
		INSERT INTO users (email, password_hash, name, storage_quota) 
		VALUES ($1, $2, $3, $4) 
		RETURNING id, email, name, role, storage_quota, storage_used, created_at, updated_at
	`
	
	err = s.db.QueryRow(query, input.Email, string(hashedPassword), input.Name, defaultQuota).Scan(
		&user.ID, &user.Email, &user.Name, &user.Role, &user.StorageQuota, &user.StorageUsed, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		return nil, err
	}

	return user, nil
}

// Login authenticates a user
func (s *UserService) Login(input *models.LoginInput) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, email, password_hash, name, role, storage_quota, storage_used, created_at, updated_at 
		FROM users WHERE email = $1
	`
	
	err := s.db.QueryRow(query, input.Email).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.Name, &user.Role, 
		&user.StorageQuota, &user.StorageUsed, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("invalid credentials")
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}

// GenerateToken generates a JWT token for a user
func (s *UserService) GenerateToken(user *models.User, secret string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 24 * 7).Unix(), // 7 days
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// GetUserByID retrieves a user by ID
func (s *UserService) GetUserByID(id string) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, email, name, role, storage_quota, storage_used, created_at, updated_at 
		FROM users WHERE id = $1
	`
	
	err := s.db.QueryRow(query, id).Scan(
		&user.ID, &user.Email, &user.Name, &user.Role, 
		&user.StorageQuota, &user.StorageUsed, &user.CreatedAt, &user.UpdatedAt,
	)
	
	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetAllUsers retrieves all users (admin only)
func (s *UserService) GetAllUsers() ([]*models.User, error) {
	query := `
		SELECT id, email, name, role, storage_quota, storage_used, created_at, updated_at 
		FROM users ORDER BY created_at DESC
	`
	
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		user := &models.User{}
		err := rows.Scan(
			&user.ID, &user.Email, &user.Name, &user.Role, 
			&user.StorageQuota, &user.StorageUsed, &user.CreatedAt, &user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

// UpdateStorageUsed updates a user's storage usage
func (s *UserService) UpdateStorageUsed(userID string, delta int64) error {
	query := `UPDATE users SET storage_used = storage_used + $1 WHERE id = $2`
	_, err := s.db.Exec(query, delta, userID)
	return err
}

// ValidateToken validates and parses a JWT token
func (s *UserService) ValidateToken(tokenString, secret string) (*models.User, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userID, ok := claims["user_id"].(string)
		if !ok {
			return nil, errors.New("invalid token claims")
		}

		return s.GetUserByID(userID)
	}

	return nil, errors.New("invalid token")
}