package usecase

import (
	"errors"
	"testing"
	"time"

	"pt-xyz/internal/customer/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockCustomerRepository struct {
	mock.Mock
}

func (m *MockCustomerRepository) Create(customer *domain.Customer) error {
	args := m.Called(customer)
	return args.Error(0)
}

func (m *MockCustomerRepository) GetByID(id string) (*domain.Customer, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Customer), args.Error(1)
}

func (m *MockCustomerRepository) GetByNIK(nik string) (*domain.Customer, error) {
	args := m.Called(nik)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Customer), args.Error(1)
}

func (m *MockCustomerRepository) GetByEmail(email string) (*domain.Customer, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Customer), args.Error(1)
}

func (m *MockCustomerRepository) Update(customer *domain.Customer) error {
	args := m.Called(customer)
	return args.Error(0)
}

func (m *MockCustomerRepository) Delete(id string) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestRegister(t *testing.T) {
	mockRepo := new(MockCustomerRepository)
	useCase := NewCustomerUseCase(mockRepo)

	t.Run("Success", func(t *testing.T) {
		req := &domain.CreateCustomerRequest{
			NIK:         "3201234567890001",
			FullName:    "Test User",
			LegalName:   "Test User Legal",
			BirthPlace:  "Jakarta",
			BirthDate:   "1990-01-01",
			Salary:      5000000,
			KTPPhoto:    "https://example.com/ktp.jpg",
			SelfiePhoto: "https://example.com/selfie.jpg",
			Email:       "test@example.com",
			PhoneNumber: "081234567890",
			Password:    "SecurePass123",
		}

		mockRepo.On("GetByNIK", req.NIK).Return(nil, errors.New("not found"))
		mockRepo.On("GetByEmail", req.Email).Return(nil, errors.New("not found"))
		mockRepo.On("Create", mock.AnythingOfType("*domain.Customer")).Return(nil)

		result, err := useCase.Register(req, 10)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, req.NIK, result.NIK)
		assert.Equal(t, req.FullName, result.FullName)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Invalid NIK", func(t *testing.T) {
		req := &domain.CreateCustomerRequest{
			NIK:      "123",
			Password: "SecurePass123",
		}

		result, err := useCase.Register(req, 10)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "invalid NIK")
	})

	t.Run("Weak Password", func(t *testing.T) {
		req := &domain.CreateCustomerRequest{
			NIK:      "3201234567890001",
			Email:    "test2@example.com",
			Password: "weak",
		}

		mockRepo.On("GetByNIK", req.NIK).Return(nil, errors.New("not found"))
		mockRepo.On("GetByEmail", req.Email).Return(nil, errors.New("not found"))

		result, err := useCase.Register(req, 10)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "security requirements")
	})

	t.Run("Duplicate NIK", func(t *testing.T) {
		req := &domain.CreateCustomerRequest{
			NIK:      "3201234567890001",
			Password: "SecurePass123",
		}

		existingCustomer := &domain.Customer{
			ID:  "existing-id",
			NIK: req.NIK,
		}

		mockRepo.On("GetByNIK", req.NIK).Return(existingCustomer, nil)

		result, err := useCase.Register(req, 10)

		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "already registered")
	})
}

func TestGetProfile(t *testing.T) {
	mockRepo := new(MockCustomerRepository)
	useCase := NewCustomerUseCase(mockRepo)

	t.Run("Success", func(t *testing.T) {
		customerID := "test-id"
		customer := &domain.Customer{
			ID:          customerID,
			NIK:         "3201234567890001",
			FullName:    "Test User",
			LegalName:   "Test User Legal",
			BirthPlace:  "Jakarta",
			BirthDate:   time.Now(),
			Salary:      5000000,
			Email:       "test@example.com",
			PhoneNumber: "081234567890",
			IsActive:    true,
			CreatedAt:   time.Now(),
		}

		mockRepo.On("GetByID", customerID).Return(customer, nil)

		result, err := useCase.GetProfile(customerID)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, customer.NIK, result.NIK)
		assert.Equal(t, customer.FullName, result.FullName)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Customer Not Found", func(t *testing.T) {
		customerID := "non-existent-id"

		mockRepo.On("GetByID", customerID).Return(nil, errors.New("customer not found"))

		result, err := useCase.GetProfile(customerID)

		assert.Error(t, err)
		assert.Nil(t, result)
		mockRepo.AssertExpectations(t)
	})
}

func TestUpdateProfile(t *testing.T) {
	mockRepo := new(MockCustomerRepository)
	useCase := NewCustomerUseCase(mockRepo)

	t.Run("Success", func(t *testing.T) {
		customerID := "test-id"
		customer := &domain.Customer{
			ID:          customerID,
			NIK:         "3201234567890001",
			FullName:    "Old Name",
			Email:       "old@example.com",
			PhoneNumber: "081234567890",
			Salary:      5000000,
		}

		updateReq := &domain.UpdateCustomerRequest{
			FullName:    "New Name",
			Email:       "new@example.com",
			PhoneNumber: "081234567891",
			Salary:      6000000,
		}

		mockRepo.On("GetByID", customerID).Return(customer, nil)
		mockRepo.On("Update", mock.AnythingOfType("*domain.Customer")).Return(nil)

		result, err := useCase.UpdateProfile(customerID, updateReq)

		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, updateReq.FullName, result.FullName)
		assert.Equal(t, updateReq.Email, result.Email)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Customer Not Found", func(t *testing.T) {
		customerID := "non-existent-id"
		updateReq := &domain.UpdateCustomerRequest{
			FullName: "New Name",
		}

		mockRepo.On("GetByID", customerID).Return(nil, errors.New("customer not found"))

		result, err := useCase.UpdateProfile(customerID, updateReq)

		assert.Error(t, err)
		assert.Nil(t, result)
		mockRepo.AssertExpectations(t)
	})
}
