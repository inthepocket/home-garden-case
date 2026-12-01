package api

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/inthepocket/home-garden-case/internal/model"
	"github.com/inthepocket/home-garden-case/internal/service"
)

// CreateUser is the request body to create a user.
type CreateUser struct {
	FirstName    *string `json:"firstName,omitempty" nullable:"true"`
	LastName     *string `json:"lastName,omitempty" nullable:"true"`
	Age          *int64  `json:"age,omitempty" minimum:"1" nullable:"true"`
	EmailAddress string  `json:"emailAddress" format:"email" minLength:"1"`
}

// Resolve trims the first name.
func (request *CreateUser) Resolve(_ huma.Context) []error {
	if request.FirstName != nil {
		trimmed := strings.TrimSpace(*request.FirstName)
		request.FirstName = &trimmed
	}
	return nil
}

// UpdateUser is the request body to update a user.
type UpdateUser CreateUser

// Resolve trims the first name.
func (request *UpdateUser) Resolve(ctx huma.Context) []error {
	return (*CreateUser)(request).Resolve(ctx)
}

// User is a user as returned by the API.
type User struct {
	UserID       int64   `json:"userId"`
	FirstName    *string `json:"firstName" nullable:"true"`
	LastName     *string `json:"lastName" nullable:"true"`
	Age          *int64  `json:"age" nullable:"true"`
	EmailAddress string  `json:"emailAddress"`
	CreatedAt    string  `json:"createdAt"`
	UpdatedAt    string  `json:"updatedAt"`
}

func toUser(user *model.User) User {
	return User{user.UserID, user.FirstName, user.LastName, user.Age, user.EmailAddress, user.CreatedAt, user.UpdatedAt}
}

func (request CreateUser) model() model.User {
	return model.User{FirstName: request.FirstName, LastName: request.LastName, Age: request.Age, EmailAddress: request.EmailAddress}
}

type UserIDInput struct {
	UserID int64 `path:"userId" minimum:"1" doc:"User ID"`
}

type userOutput struct{ Body User }

func registerUsers(humaAPI huma.API, svc *service.UserService, log *slog.Logger) {
	huma.Register(humaAPI, huma.Operation{
		OperationID: "get-all-users", Method: http.MethodGet, Path: "/users",
		Summary: "Get all users", Tags: []string{"users"}, Errors: []int{500},
	}, func(ctx context.Context, _ *struct{}) (*struct{ Body []User }, error) {
		users, err := svc.GetAll(ctx)
		if err != nil {
			return nil, toHTTPError(log, err)
		}
		out := make([]User, 0, len(users))
		for index := range users {
			out = append(out, toUser(&users[index]))
		}
		return &struct{ Body []User }{out}, nil
	})

	huma.Register(humaAPI, huma.Operation{
		OperationID: "get-user-by-id", Method: http.MethodGet, Path: "/users/{userId}",
		Summary: "Get user by ID", Tags: []string{"users"}, Errors: []int{400, 404, 500},
	}, func(ctx context.Context, in *UserIDInput) (*userOutput, error) {
		user, err := svc.GetByID(ctx, in.UserID)
		if err != nil {
			return nil, toHTTPError(log, err)
		}
		return &userOutput{toUser(user)}, nil
	})

	huma.Register(humaAPI, huma.Operation{
		OperationID: "get-user-by-email", Method: http.MethodGet, Path: "/users/email/{emailAddress}",
		Summary: "Get user by email address", Tags: []string{"users"}, Errors: []int{400, 404, 500},
	}, func(ctx context.Context, in *struct {
		Email string `path:"emailAddress" format:"email" doc:"Email address"`
	}) (*userOutput, error) {
		user, err := svc.GetByEmail(ctx, in.Email)
		if err != nil {
			return nil, toHTTPError(log, err)
		}
		return &userOutput{toUser(user)}, nil
	})

	huma.Register(humaAPI, huma.Operation{
		OperationID: "create-user", Method: http.MethodPost, Path: "/users", DefaultStatus: http.StatusCreated,
		Summary: "Create user", Tags: []string{"users"}, Errors: []int{400, 409, 500},
	}, func(ctx context.Context, in *struct{ Body CreateUser }) (*userOutput, error) {
		user, err := svc.Create(ctx, in.Body.model())
		if err != nil {
			return nil, toHTTPError(log, err)
		}
		return &userOutput{toUser(user)}, nil
	})

	huma.Register(humaAPI, huma.Operation{
		OperationID: "update-user", Method: http.MethodPut, Path: "/users/{userId}",
		Summary: "Update user", Tags: []string{"users"}, Errors: []int{400, 404, 409, 500},
	}, func(ctx context.Context, in *struct {
		UserIDInput
		Body UpdateUser
	}) (*userOutput, error) {
		user, err := svc.Update(ctx, in.UserID, CreateUser(in.Body).model())
		if err != nil {
			return nil, toHTTPError(log, err)
		}
		return &userOutput{toUser(user)}, nil
	})

	huma.Register(humaAPI, huma.Operation{
		OperationID: "delete-user", Method: http.MethodDelete, Path: "/users/{userId}", DefaultStatus: http.StatusNoContent,
		Summary: "Delete user", Tags: []string{"users"}, Errors: []int{400, 404, 500},
	}, func(ctx context.Context, in *UserIDInput) (*emptyOutput, error) {
		if err := svc.Delete(ctx, in.UserID); err != nil {
			return nil, toHTTPError(log, err)
		}
		return &emptyOutput{}, nil
	})
}
