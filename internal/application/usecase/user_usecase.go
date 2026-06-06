package usecase

import (
	"fmt"

	"github.com/faizalardhi16/go-clean-arch/internal/domain/entity"
	"github.com/faizalardhi16/go-clean-arch/internal/domain/repository"
)

type UserUseCase struct {
	repo repository.UserRepository
}

func NewUserUseCase(repo repository.UserRepository) *UserUseCase {
	return &UserUseCase{repo: repo}
}

func (uc *UserUseCase) GetUsers(skip, limit int) ([]entity.User, error) {
	return uc.repo.FindAll(skip, limit)
}

func (uc *UserUseCase) GetUser(id int) (*entity.User, error) {
	return uc.repo.FindByID(id)
}

func (uc *UserUseCase) CreateUser(email, name string) (*entity.User, error) {
	existing, _ := uc.repo.FindByEmail(email)
	if existing != nil {
		return nil, fmt.Errorf("user with email %s already exists", email)
	}
	user := &entity.User{Email: email, Name: name, IsActive: true}
	if err := uc.repo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (uc *UserUseCase) UpdateUser(id int, email, name *string, isActive *bool) (*entity.User, error) {
	user, err := uc.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if email != nil { user.Email = *email }
	if name != nil { user.Name = *name }
	if isActive != nil { user.IsActive = *isActive }
	if err := uc.repo.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (uc *UserUseCase) DeleteUser(id int) error {
	return uc.repo.Delete(id)
}
