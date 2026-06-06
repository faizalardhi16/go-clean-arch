package repository

import "github.com/faizalardhi16/go-clean-arch/internal/domain/entity"

type UserRepository interface {
	FindAll(skip, limit int) ([]entity.User, error)
	FindByID(id int) (*entity.User, error)
	FindByEmail(email string) (*entity.User, error)
	Create(user *entity.User) error
	Update(user *entity.User) error
	Delete(id int) error
}
