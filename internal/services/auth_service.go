package services

import (
	"database/sql"
	"errors"
	"time"

	"auth-service/internal/config"
	"auth-service/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	db     *sql.DB
	config *config.Config
}

func NewAuthService(db *sql.DB, config *config.Config) *AuthService {
	return &AuthService{
		db:     db,
		config: config,
	}
}

func (s *AuthService) Register(req *models.RegisterRequest) (*models.AuthResponse, error) {
	// Check if user already exists
	var exists int
	err := s.db.QueryRow("SELECT 1 FROM users WHERE username = ? OR email = ?", req.Username, req.Email).Scan(&exists)
	if err == nil {
		return nil, errors.New("username or email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Insert user into database
	result, err := s.db.Exec(
		"INSERT INTO users (username, email, password_hash) VALUES (?, ?, ?)",
		req.Username, req.Email, string(hashedPassword),
	)
	if err != nil {
		return nil, err
	}

	userID, _ := result.LastInsertId()

	// Generate JWT token
	token, err := s.generateToken(int(userID))
	if err != nil {
		return nil, err
	}

	user := models.User{
		ID:        int(userID),
		Username:  req.Username,
		Email:     req.Email,
		CreatedAt: time.Now(),
	}

	return &models.AuthResponse{
		Token: token,
		User:  user,
	}, nil
}

func (s *AuthService) Login(req *models.LoginRequest) (*models.AuthResponse, error) {
	// Validate input
	if req.Username == "" && req.Email == "" {
		return nil, errors.New("either username or email is required")
	}
	if req.Password == "" {
		return nil, errors.New("password is required")
	}

	// Get user from database
	var user models.User
	var passwordHash string
	var err error

	if req.Username != "" {
		err = s.db.QueryRow(
			"SELECT id, username, email, password_hash, created_at FROM users WHERE username = ?",
			req.Username,
		).Scan(&user.ID, &user.Username, &user.Email, &passwordHash, &user.CreatedAt)

		if err == sql.ErrNoRows && req.Email != "" {
			err = s.db.QueryRow(
				"SELECT id, username, email, password_hash, created_at FROM users WHERE email = ?",
				req.Email,
			).Scan(&user.ID, &user.Username, &user.Email, &passwordHash, &user.CreatedAt)
		}
	} else if req.Email != "" {
		err = s.db.QueryRow(
			"SELECT id, username, email, password_hash, created_at FROM users WHERE email = ?",
			req.Email,
		).Scan(&user.ID, &user.Username, &user.Email, &passwordHash, &user.CreatedAt)
	}

	if err == sql.ErrNoRows {
		return nil, errors.New("invalid credentials")
	}
	if err != nil {
		return nil, err
	}

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Generate JWT token
	token, err := s.generateToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &models.AuthResponse{
		Token: token,
		User:  user,
	}, nil
}

func (s *AuthService) ValidateToken(tokenString string) (*models.ValidateTokenResponse, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.config.JWT.SecretKey), nil
	})

	if err != nil || !token.Valid {
		return &models.ValidateTokenResponse{Valid: false}, nil
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return &models.ValidateTokenResponse{Valid: false}, nil
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		return &models.ValidateTokenResponse{Valid: false}, nil
	}

	return &models.ValidateTokenResponse{
		Valid:  true,
		UserID: int(userID),
	}, nil
}

func (s *AuthService) generateToken(userID int) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Duration(s.config.JWT.Expiry) * time.Hour).Unix(),
	})

	return token.SignedString([]byte(s.config.JWT.SecretKey))
}
