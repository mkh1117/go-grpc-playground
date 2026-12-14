package user

import (
	"context"
	"strings"

	"github.com/mkh1117/go-grpc-playground/gen/userpb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

type Handler struct {
	userpb.UnimplementedUserServiceServer
	db  *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler{
	return &Handler{
		db: db,
	}
}



func (h *Handler) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.UserResponse, error){

	if strings.TrimSpace(req.GetName()) == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	if strings.TrimSpace(req.GetEmail()) == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}

	// Create database model
	newUser := User{
		Name:  req.GetName(),
		Email: req.GetEmail(),
		Age:   req.GetAge(),
	}

	// Save to database
	if err := h.db.WithContext(ctx).Create(&newUser).Error; err != nil {
		return nil, status.Error(codes.Internal, "failed to create user")
	}

	
	return &userpb.UserResponse{
	    User: &userpb.User{
	        Id:        newUser.ID,
	        Name:      newUser.Name,
	        Email:     newUser.Email,
	        Age:       newUser.Age,
	        CreatedAt: timestamppb.New(newUser.CreatedAt),
	        UpdatedAt: timestamppb.New(newUser.UpdatedAt),
	    },
	}, nil
}


func (h *Handler) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.UserResponse, error){

	if req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}

	var foundUser User

	err := h.db.WithContext(ctx).
		First(&foundUser, req.GetId()).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "user not found")
		}

		return nil, status.Error(codes.Internal, "failed to get user")
	}

	return &userpb.UserResponse{
    	User: &userpb.User{
    	    Id:        foundUser.ID,
    	    Name:      foundUser.Name,
    	    Email:     foundUser.Email,
    	    Age:       foundUser.Age,
    	    CreatedAt: timestamppb.New(foundUser.CreatedAt),
    	    UpdatedAt: timestamppb.New(foundUser.UpdatedAt),
    	},
}, nil

}

func (h *Handler) DeleteUser(ctx context.Context,req *userpb.DeleteUserRequest) (*userpb.DeleteUserResponse, error){
	if req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}

	var DeleteUser User

	result := h.db.Delete(&DeleteUser,req.GetId())

	if result.Error != nil{
		return nil, status.Error(
            codes.Internal,
            "failed to delete user",
        )
	}

	if result.RowsAffected == 0 {
        return nil, status.Error(
            codes.NotFound,
            "user not found",
        )
    }

    return &userpb.DeleteUserResponse{
        Success: true,
    }, nil


}