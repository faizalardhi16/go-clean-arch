package repository

import (
	"github.com/faizalardhi16/go-clean-arch/internal/domain/entity"
	"gorm.io/gorm"
)

type userRepositoryImpl struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB, dbType string) *userRepositoryImpl {
	db.AutoMigrate(&entity.User{})
	return &userRepositoryImpl{db: db}
}

func (r *userRepositoryImpl) FindAll(skip, limit int) ([]entity.User, error) {
	var users []entity.User
	err := r.db.Offset(skip).Limit(limit).Find(&users).Error
	return users, err
}

func (r *userRepositoryImpl) FindByID(id int) (*entity.User, error) {
	var user entity.User
	err := r.db.First(&user, id).Error
	if err != nil { return nil, err }
	return &user, nil
}

func (r *userRepositoryImpl) FindByEmail(email string) (*entity.User, error) {
	var user entity.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil { return nil, err }
	return &user, nil
}

func (r *userRepositoryImpl) Create(user *entity.User) error {
	return r.db.Create(user).Error
}

func (r *userRepositoryImpl) Update(user *entity.User) error {
	return r.db.Save(user).Error
}

func (r *userRepositoryImpl) Delete(id int) error {
	return r.db.Delete(&entity.User{}, id).Error
}
