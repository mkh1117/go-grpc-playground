package user

import (
	"context"
	"io"
	"strings"

	"github.com/mkh1117/go-grpc-playground/gen/userpb"
	"google.golang.org/grpc"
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


func (h *Handler) UpdateUser(ctx context.Context,req *userpb.UpdateUserRequest) (*userpb.UserResponse, error){

	if req.Id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid user id")
	}

	if req.GetName() == "" || req.GetEmail() == "" {
        return nil, status.Error(codes.InvalidArgument, "name and email are required")
    }

	result := h.db.Model(&User{}).
        Where("id = ?", req.GetId()).
        Updates(map[string]interface{}{
            "name":  req.GetName(),
            "email": req.GetEmail(),
            "age":   req.GetAge(),
        })

    if result.Error != nil {
        return nil, status.Error(codes.Internal, "failed to update user")
    }

    if result.RowsAffected == 0 {
        return nil, status.Error(codes.NotFound, "user not found")
    }

    var user User

    if err := h.db.First(&user, req.GetId()).Error; err != nil {
        return nil, status.Error(codes.Internal, "failed to retrieve updated user")
    }

    return &userpb.UserResponse{
        User: &userpb.User{
            Id:    user.ID,
            Name:  user.Name,
            Email: user.Email,
            Age:   user.Age,
        },
    }, nil

}


func (h *Handler) ListUsers(ctx context.Context,req *userpb.ListUsersRequest) (*userpb.ListUsersResponse, error){

	page := req.GetPage()
    pageSize := req.GetPageSize()

    // Default pagination
    if page == 0 {
        page = 1
    }

    if pageSize == 0 {
        pageSize = 10
    }

   
    if pageSize > 100 {
        pageSize = 100
    }

    var users []User
    var totalCount int64

    query := h.db.WithContext(ctx).Model(&User{})

   
    search := req.GetSearch()

    if search != "" {
        searchQuery := "%" + search + "%"

        query = query.Where(
            "name ILIKE ? OR email ILIKE ?",
            searchQuery,
            searchQuery,
        )
    }

    
    if err := query.Count(&totalCount).Error; err != nil {
        return nil, status.Error(
            codes.Internal,
            "failed to count users",
        )
    }

   
    offset := int((page - 1) * pageSize)

    if err := query.
        Order("id ASC").
        Limit(int(pageSize)).
        Offset(offset).
        Find(&users).Error; err != nil {

        return nil, status.Error(
            codes.Internal,
            "failed to retrieve users",
        )
    }

  
    pbUsers := make([]*userpb.User, 0, len(users))

    for _, user := range users {
        pbUsers = append(pbUsers, &userpb.User{
            Id:    user.ID,
            Name:  user.Name,
            Email: user.Email,
            Age:   user.Age,
        })
    }

    return &userpb.ListUsersResponse{
        Users:      pbUsers,
        TotalCount: uint64(totalCount),
        Page:       page,
        PageSize:   pageSize,
    }, nil

}


func (h *Handler) StreamUsers( _ *userpb.Empty, stream grpc.ServerStreamingServer[userpb.User]) error{

	var users []User

  
    if err := h.db.WithContext(stream.Context()).Order("id ASC").Find(&users).Error; err != nil {

        return status.Errorf(codes.Internal, "failed to fetch users: %v", err)

    }

   
    for _, u := range users {

        user := &userpb.User{
            Id:        u.ID,
            Name:      u.Name,
            Email:     u.Email,
            Age:       u.Age,
            CreatedAt: timestamppb.New(u.CreatedAt),
            UpdatedAt: timestamppb.New(u.UpdatedAt),
        }

        if err := stream.Send(user); err != nil {
            return err
        }
    }

    return nil

}



func (h *Handler) CreateUsers(stream grpc.ClientStreamingServer[userpb.CreateUserRequest,userpb.CreateUsersResponse,]) error {

    var users []User

    // دریافت پیام‌ها از کلاینت
    for {
        req, err := stream.Recv()

        if err == io.EOF {
            break
        }

        if err != nil {
            return err
        }

        user := User{
            Name:  req.Name,
            Email: req.Email,
            Age:   req.Age,
        }

        users = append(users, user)
    }

    // ذخیره کاربران در دیتابیس
    if len(users) > 0 {
        if err := h.db.WithContext(stream.Context()).Create(&users).Error; err != nil {
            return status.Errorf(codes.Internal, "failed to create users: %v", err)
        }
    }

    // ارسال پاسخ نهایی به کلاینت
    return stream.SendAndClose(&userpb.CreateUsersResponse{
        CreatedCount: uint32(len(users)),
    })
}