package repository

import (
	"sync"
	"time"

	"database-sync/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LoginAttempt struct {
	Count     int
	FirstFail time.Time
}

type UserRepository struct {
	db             *gorm.DB
	mu             sync.RWMutex
	loginAttempts  map[string]*LoginAttempt
	attemptTTL     time.Duration
	maxAttempts    int
	lockoutDuration time.Duration
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		db:              db,
		loginAttempts:   make(map[string]*LoginAttempt),
		attemptTTL:      15 * time.Minute,
		maxAttempts:     5,
		lockoutDuration: 15 * time.Minute,
	}
}

func (r *UserRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByID(id uuid.UUID) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

func (r *UserRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.User{}, "id = ?", id).Error
}

func (r *UserRepository) List() ([]model.User, error) {
	var users []model.User
	err := r.db.Order("created_at DESC").Find(&users).Error
	return users, err
}

// LoginAttempt management

func (r *UserRepository) RecordFailedAttempt(email string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	attempt, exists := r.loginAttempts[email]
	now := time.Now()

	if !exists || now.Sub(attempt.FirstFail) > r.attemptTTL {
		r.loginAttempts[email] = &LoginAttempt{
			Count:     1,
			FirstFail: now,
		}
		return
	}

	attempt.Count++
}

func (r *UserRepository) IsLockedOut(email string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	attempt, exists := r.loginAttempts[email]
	if !exists {
		return false
	}

	if time.Since(attempt.FirstFail) > r.attemptTTL {
		return false
	}

	return attempt.Count >= r.maxAttempts
}

func (r *UserRepository) GetLockoutRemaining(email string) time.Duration {
	r.mu.RLock()
	defer r.mu.RUnlock()

	attempt, exists := r.loginAttempts[email]
	if !exists || attempt.Count < r.maxAttempts {
		return 0
	}

	elapsed := time.Since(attempt.FirstFail)
	if elapsed >= r.attemptTTL {
		return 0
	}

	return r.attemptTTL - elapsed
}

func (r *UserRepository) ClearAttempts(email string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.loginAttempts, email)
}

func (r *UserRepository) CleanupStaleAttempts() {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	for email, attempt := range r.loginAttempts {
		if now.Sub(attempt.FirstFail) > r.attemptTTL {
			delete(r.loginAttempts, email)
		}
	}
}
