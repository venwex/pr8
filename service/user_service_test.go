package service

import (
	"errors"
	"example/repository"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"testing"
)

func TestGetUserByID(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)
	user := &repository.User{ID: 1, Name: "Bakytzhan Agai"}
	mockRepo.EXPECT().GetUserByID(1).Return(user, nil)
	result, err := userService.GetUserById(1)
	assert.NoError(t, err)
	assert.Equal(t, user, result)
}

func TestCreateUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)
	user := &repository.User{ID: 1, Name: "Bakytzhan Agai"}
	mockRepo.EXPECT().CreateUser(user).Return(nil)
	err := userService.CreateUser(user)
	assert.NoError(t, err)
}

func TestRegisterUser_UserExists(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	user := &repository.User{ID: 1, Name: "Test"}

	mockRepo.EXPECT().
		GetByEmail("test@mail.com").
		Return(user, nil)

	err := userService.RegisterUser(user, "test@mail.com")

	assert.Error(t, err)
	assert.Equal(t, "user with this email already exists", err.Error())
}

func TestRegisterUser_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	user := &repository.User{ID: 2, Name: "New User"}

	mockRepo.EXPECT().
		GetByEmail("new@mail.com").
		Return(nil, nil)

	mockRepo.EXPECT().
		CreateUser(user).
		Return(nil)

	err := userService.RegisterUser(user, "new@mail.com")

	assert.NoError(t, err)
}

func TestRegisterUser_CreateUserError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	user := &repository.User{ID: 3, Name: "Fail User"}

	mockRepo.EXPECT().
		GetByEmail("fail@mail.com").
		Return(nil, nil)

	mockRepo.EXPECT().
		CreateUser(user).
		Return(errors.New("db error"))

	err := userService.RegisterUser(user, "fail@mail.com")

	assert.Error(t, err)
}

func TestUpdateUserName_EmptyName(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	err := userService.UpdateUserName(1, "")

	assert.Error(t, err)
	assert.Equal(t, "name cannot be empty", err.Error())
}

func TestUpdateUserName_UserNotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	mockRepo.EXPECT().
		GetUserByID(1).
		Return(nil, errors.New("not found"))

	err := userService.UpdateUserName(1, "NewName")

	assert.Error(t, err)
}

func TestUpdateUserName_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	user := &repository.User{ID: 1, Name: "OldName"}

	mockRepo.EXPECT().
		GetUserByID(1).
		Return(user, nil)

	mockRepo.EXPECT().
		UpdateUser(gomock.Any()).
		DoAndReturn(func(u *repository.User) error {
			assert.Equal(t, "NewName", u.Name)
			return nil
		})

	err := userService.UpdateUserName(1, "NewName")

	assert.NoError(t, err)
}

func TestUpdateUserName_UpdateFails(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	user := &repository.User{ID: 1, Name: "OldName"}

	mockRepo.EXPECT().
		GetUserByID(1).
		Return(user, nil)

	mockRepo.EXPECT().
		UpdateUser(user).
		Return(errors.New("update failed"))

	err := userService.UpdateUserName(1, "NewName")

	assert.Error(t, err)
}

func TestDeleteUser_AdminDelete(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	err := userService.DeleteUser(1)

	assert.Error(t, err)
	assert.Equal(t, "it is not allowed to delete admin user", err.Error())
}

func TestDeleteUser_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	mockRepo.EXPECT().
		DeleteUser(2).
		Return(nil)

	err := userService.DeleteUser(2)

	assert.NoError(t, err)
}

func TestDeleteUser_RepoError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := repository.NewMockUserRepository(ctrl)
	userService := NewUserService(mockRepo)

	mockRepo.EXPECT().
		DeleteUser(2).
		Return(errors.New("db error"))

	err := userService.DeleteUser(2)

	assert.Error(t, err)
}
