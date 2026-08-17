package store

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"energia/models"
)

var (
	ErrUserNotFound    = errors.New("usuario no encontrado")
	ErrEmailTaken      = errors.New("el correo ya está registrado")
	ErrInvalidPassword = errors.New("contraseña incorrecta")
	ErrSessionExpired  = errors.New("sesión expirada")
	ErrSessionNotFound = errors.New("sesión no encontrada")
	ErrInvalidRole     = errors.New("rol inválido")
	ErrOTPNotFound     = errors.New("código no encontrado o expirado")
	ErrOTPInvalid      = errors.New("código incorrecto")
)

type OTPEntry struct {
	Code      string
	ExpiresAt time.Time
}

const dbFile = "data.json"

type dbData struct {
	Users   map[string]*models.User `json:"users"`
	ByEmail map[string]string       `json:"by_email"`
}

type Store struct {
	mu       sync.RWMutex
	users    map[string]*models.User
	byEmail  map[string]string
	sessions map[string]*models.Session
	otps     map[string]*OTPEntry
}

func New() *Store {
	s := &Store{
		users:    make(map[string]*models.User),
		byEmail:  make(map[string]string),
		sessions: make(map[string]*models.Session),
		otps:     make(map[string]*OTPEntry),
	}
	s.load()
	if _, exists := s.byEmail["admin@energia.com"]; !exists {
		s.seedAdmin()
	}
	return s
}

func (s *Store) seedAdmin() {
	admin := &models.User{
		ID:           newID(),
		FullName:     "Administrador",
		Email:        "admin@energia.com",
		PasswordHash: hashPassword("123456"),
		RoleID:       models.RoleAdmin,
		CreatedAt:    time.Now(),
	}
	s.users[admin.ID] = admin
	s.byEmail[admin.Email] = admin.ID
	s.save()
}

func (s *Store) load() {
	f, err := os.ReadFile(dbFile)
	if err != nil {
		return
	}
	var d dbData
	if err := json.Unmarshal(f, &d); err != nil {
		fmt.Printf("⚠️  Error leyendo %s: %v\n", dbFile, err)
		return
	}
	s.users = d.Users
	s.byEmail = d.ByEmail
	fmt.Printf("✅ Datos cargados desde %s (%d usuarios)\n", dbFile, len(s.users))
}

func (s *Store) save() {
	d := dbData{Users: s.users, ByEmail: s.byEmail}
	f, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		fmt.Printf("⚠️  Error serializando datos: %v\n", err)
		return
	}
	if err := os.WriteFile(dbFile, f, 0644); err != nil {
		fmt.Printf("⚠️  Error guardando %s: %v\n", dbFile, err)
	}
}

func (s *Store) CreateUser(fullName, email, password, roleID string) (*models.User, error) {
	if _, ok := models.Roles[roleID]; !ok {
		return nil, ErrInvalidRole
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.byEmail[email]; exists {
		return nil, ErrEmailTaken
	}
	user := &models.User{
		ID:           newID(),
		FullName:     fullName,
		Email:        email,
		PasswordHash: hashPassword(password),
		RoleID:       roleID,
		CreatedAt:    time.Now(),
	}
	s.users[user.ID] = user
	s.byEmail[email] = user.ID
	s.save()
	return user, nil
}

func (s *Store) GetUserByEmail(email string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.byEmail[email]
	if !ok {
		return nil, ErrUserNotFound
	}
	return s.users[id], nil
}

func (s *Store) GetUserByID(id string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return u, nil
}

func (s *Store) AuthenticateUser(email, password string) (*models.User, error) {
	user, err := s.GetUserByEmail(email)
	if err != nil {
		return nil, ErrUserNotFound
	}
	if user.PasswordHash != hashPassword(password) {
		return nil, ErrInvalidPassword
	}
	return user, nil
}

func (s *Store) UpdatePassword(email, newPassword string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.byEmail[email]
	if !ok {
		return ErrUserNotFound
	}
	s.users[id].PasswordHash = hashPassword(newPassword)
	s.save()
	return nil
}

func (s *Store) CreateSession(userID string) (*models.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session := &models.Session{
		ID:        newID(),
		UserID:    userID,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	s.sessions[session.ID] = session
	return session, nil
}

func (s *Store) GetSession(sessionID string) (*models.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sess, ok := s.sessions[sessionID]
	if !ok {
		return nil, ErrSessionNotFound
	}
	if time.Now().After(sess.ExpiresAt) {
		return nil, ErrSessionExpired
	}
	return sess, nil
}

func (s *Store) DeleteSession(sessionID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, sessionID)
}

func (s *Store) SaveOTP(email, code string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.otps[email] = &OTPEntry{
		Code:      code,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}
}

func (s *Store) VerifyOTP(email, code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.otps[email]
	if !ok || time.Now().After(entry.ExpiresAt) {
		delete(s.otps, email)
		return ErrOTPNotFound
	}
	if entry.Code != code {
		return ErrOTPInvalid
	}
	delete(s.otps, email)
	return nil
}

func hashPassword(password string) string {
	h := sha256.Sum256([]byte(password))
	return hex.EncodeToString(h[:])
}

func newID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func GenerateOTPCode() string {
	b := make([]byte, 3)
	rand.Read(b)
	n := (int(b[0])<<16|int(b[1])<<8|int(b[2]))%900000 + 100000
	return fmt.Sprintf("%06d", n)
}