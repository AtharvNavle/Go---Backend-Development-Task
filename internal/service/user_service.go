package service

import (
	"context"
	"time"
	"user-age-api/internal/models"
	"user-age-api/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (s *UserService) Create(ctx context.Context, req models.CreateUserRequest) (models.User, error) {
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return models.User{}, err
	}

	dbUser, err := s.repo.Create(ctx, req.Name, dob)
	if err != nil {
		return models.User{}, err
	}

	return models.User{
		ID:   dbUser.ID,
		Name: dbUser.Name,
		DOB:  dbUser.Dob,
	}, nil
}

func (s *UserService) GetByID(ctx context.Context, id int32) (models.UserWithAge, error) {
	dbUser, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.UserWithAge{}, err
	}

	age := calculateAge(dbUser.Dob)

	return models.UserWithAge{
		ID:   dbUser.ID,
		Name: dbUser.Name,
		DOB:  dbUser.Dob.Format("2006-01-02"),
		Age:  age,
	}, nil
}

func (s *UserService) List(ctx context.Context, page, pageSize int) (models.PaginatedUsersResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	limit := int32(pageSize)
	offset := int32((page - 1) * pageSize)

	dbUsers, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return models.PaginatedUsersResponse{}, err
	}

	total, err := s.repo.Count(ctx)
	if err != nil {
		return models.PaginatedUsersResponse{}, err
	}

	users := make([]models.UserWithAge, len(dbUsers))
	for i, dbUser := range dbUsers {
		age := calculateAge(dbUser.Dob)
		users[i] = models.UserWithAge{
			ID:   dbUser.ID,
			Name: dbUser.Name,
			DOB:  dbUser.Dob.Format("2006-01-02"),
			Age:  age,
		}
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return models.PaginatedUsersResponse{
		Users:      users,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

func (s *UserService) Update(ctx context.Context, id int32, req models.UpdateUserRequest) (models.User, error) {
	dob, err := time.Parse("2006-01-02", req.DOB)
	if err != nil {
		return models.User{}, err
	}

	dbUser, err := s.repo.Update(ctx, id, req.Name, dob)
	if err != nil {
		return models.User{}, err
	}

	return models.User{
		ID:   dbUser.ID,
		Name: dbUser.Name,
		DOB:  dbUser.Dob,
	}, nil
}

func (s *UserService) Delete(ctx context.Context, id int32) error {
	return s.repo.Delete(ctx, id)
}

func CalculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()
	if now.YearDay() < dob.YearDay() {
		age--
	}
	if age < 0 {
		age = 0
	}
	return age
}

func calculateAge(dob time.Time) int {
	return CalculateAge(dob)
}
