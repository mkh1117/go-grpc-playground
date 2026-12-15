package user

import (
	"context"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/mkh1117/go-grpc-playground/gen/userpb"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	host := getEnv("DB_HOST", "localhost")
	user := getEnv("DB_USER", "grpc_user")
	password := getEnv("DB_PASSWORD", "grpc_password")
	dbname := getEnv("DB_NAME_TEST", "grpc_test_db")
	port := getEnv("DB_PORT", "5433")

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, password, dbname, port,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	err = db.Migrator().DropTable(&User{})
	require.NoError(t, err)

	err = db.AutoMigrate(&User{})
	require.NoError(t, err)

	return db
}

func TestCreateUser(t *testing.T) {
	db := setupTestDB(t)
	handler := NewHandler(db)

	t.Run("success", func(t *testing.T) {
		res, err := handler.CreateUser(context.Background(), &userpb.CreateUserRequest{
			Name:  "Meysam",
			Email: "meysam@example.com",
			Age:   25,
		})

		require.NoError(t, err)
		require.NotNil(t, res)
		require.NotNil(t, res.User)

		require.Equal(t, "Meysam", res.User.Name)
		require.Equal(t, "meysam@example.com", res.User.Email)
		require.Equal(t, uint32(25), res.User.Age)
		require.NotZero(t, res.User.Id)
	})

	t.Run("empty name", func(t *testing.T) {
		_, err := handler.CreateUser(context.Background(), &userpb.CreateUserRequest{
			Name:  " ",
			Email: "test@example.com",
			Age:   25,
		})

		require.Error(t, err)
		require.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("empty email", func(t *testing.T) {
		_, err := handler.CreateUser(context.Background(), &userpb.CreateUserRequest{
			Name: "Test",
			Age:  25,
		})

		require.Error(t, err)
		require.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("duplicate email", func(t *testing.T) {
		req := &userpb.CreateUserRequest{
			Name:  "Ali",
			Email: "ali@example.com",
			Age:   25,
		}

		_, err := handler.CreateUser(context.Background(), req)
		require.NoError(t, err)

		_, err = handler.CreateUser(context.Background(), req)

		require.Error(t, err)
		require.Equal(t, codes.Internal, status.Code(err))
	})
}

func TestGetUser(t *testing.T) {
	db := setupTestDB(t)
	handler := NewHandler(db)

	// Prepare test data
	testUser := User{
		Name:  "Meysam",
		Email: "meysam@example.com",
		Age:   25,
	}

	require.NoError(t, db.Create(&testUser).Error)

	t.Run("success", func(t *testing.T) {
		res, err := handler.GetUser(context.Background(), &userpb.GetUserRequest{
			Id: testUser.ID,
		})

		require.NoError(t, err)
		require.NotNil(t, res.User)

		require.Equal(t, testUser.ID, res.User.Id)
		require.Equal(t, testUser.Name, res.User.Name)
		require.Equal(t, testUser.Email, res.User.Email)
	})

	t.Run("user not found", func(t *testing.T) {
		_, err := handler.GetUser(context.Background(), &userpb.GetUserRequest{
			Id: 999999,
		})

		require.Error(t, err)
		require.Equal(t, codes.NotFound, status.Code(err))
	})

	t.Run("invalid id", func(t *testing.T) {
		_, err := handler.GetUser(context.Background(), &userpb.GetUserRequest{
			Id: 0,
		})

		require.Error(t, err)
		require.Equal(t, codes.InvalidArgument, status.Code(err))
	})
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func TestUpdateUser(t *testing.T) {
	db := setupTestDB(t)
	handler := NewHandler(db)

	testUser := User{
		Name:  "Meysam",
		Email: "meysam@example.com",
		Age:   25,
	}
	require.NoError(t, db.Create(&testUser).Error)

	t.Run("success", func(t *testing.T) {
		res, err := handler.UpdateUser(context.Background(), &userpb.UpdateUserRequest{
			Id:    testUser.ID,
			Name:  "Updated",
			Email: "updated@example.com",
			Age:   26,
		})

		require.NoError(t, err)
		require.Equal(t, "Updated", res.User.Name)
		require.Equal(t, "updated@example.com", res.User.Email)
		require.Equal(t, uint32(26), res.User.Age)
	})

	t.Run("invalid id", func(t *testing.T) {
		_, err := handler.UpdateUser(context.Background(), &userpb.UpdateUserRequest{
			Id: 0,
		})

		require.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("user not found", func(t *testing.T) {
		_, err := handler.UpdateUser(context.Background(), &userpb.UpdateUserRequest{
			Id:    999999,
			Name:  "Unknown",
			Email: "unknown@example.com",
			Age:   20,
		})

		require.Equal(t, codes.NotFound, status.Code(err))
	})
}

func TestDeleteUser(t *testing.T) {
	db := setupTestDB(t)
	handler := NewHandler(db)

	testUser := User{
		Name:  "Ali",
		Email: "ali@example.com",
		Age:   25,
	}
	require.NoError(t, db.Create(&testUser).Error)

	t.Run("success", func(t *testing.T) {
		res, err := handler.DeleteUser(context.Background(), &userpb.DeleteUserRequest{
			Id: testUser.ID,
		})

		require.NoError(t, err)
		require.True(t, res.Success)

		var deleted User
		err = db.First(&deleted, testUser.ID).Error
		require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	})

	t.Run("user not found", func(t *testing.T) {
		_, err := handler.DeleteUser(context.Background(), &userpb.DeleteUserRequest{
			Id: 999999,
		})

		require.Equal(t, codes.NotFound, status.Code(err))
	})

	t.Run("invalid id", func(t *testing.T) {
		_, err := handler.DeleteUser(context.Background(), &userpb.DeleteUserRequest{
			Id: 0,
		})

		require.Equal(t, codes.InvalidArgument, status.Code(err))
	})
}

func TestListUsers(t *testing.T) {
	db := setupTestDB(t)
	handler := NewHandler(db)

	users := []User{
		{Name: "Ali", Email: "ali@example.com", Age: 20},
		{Name: "Reza", Email: "reza@example.com", Age: 25},
		{Name: "Sara", Email: "sara@example.com", Age: 24},
		{Name: "Meysam", Email: "meysam@example.com", Age: 26},
		{Name: "Amir", Email: "amir@example.com", Age: 23},
	}

	require.NoError(t, db.Create(&users).Error)

	t.Run("pagination", func(t *testing.T) {
		res, err := handler.ListUsers(context.Background(), &userpb.ListUsersRequest{
			Page:     2,
			PageSize: 2,
		})

		require.NoError(t, err)
		require.Equal(t, uint64(5), res.TotalCount)
		require.Len(t, res.Users, 2)
		require.Equal(t, "Sara", res.Users[0].Name)
		require.Equal(t, "Meysam", res.Users[1].Name)
	})

	t.Run("search", func(t *testing.T) {
		res, err := handler.ListUsers(context.Background(), &userpb.ListUsersRequest{
			Search: "meysam",
		})

		require.NoError(t, err)
		require.Equal(t, uint64(1), res.TotalCount)
		require.Len(t, res.Users, 1)
		require.Equal(t, "Meysam", res.Users[0].Name)
	})

	t.Run("default pagination", func(t *testing.T) {
		res, err := handler.ListUsers(context.Background(), &userpb.ListUsersRequest{})

		require.NoError(t, err)
		require.Equal(t, uint32(1), res.Page)
		require.Equal(t, uint32(10), res.PageSize)
		require.Len(t, res.Users, 5)
	})

	t.Run("empty result", func(t *testing.T) {
		res, err := handler.ListUsers(context.Background(), &userpb.ListUsersRequest{
			Search: "not-found",
		})

		require.NoError(t, err)
		require.Equal(t, uint64(0), res.TotalCount)
		require.Empty(t, res.Users)
	})
}

type mockServerStream struct {
	ctx   context.Context
	users []*userpb.User
}

func (m *mockServerStream) Send(u *userpb.User) error {
	m.users = append(m.users, u)
	return nil
}

func (m *mockServerStream) SetHeader(metadata.MD) error {
	return nil
}

func (m *mockServerStream) SendHeader(metadata.MD) error {
	return nil
}

func (m *mockServerStream) SetTrailer(metadata.MD) {}

func (m *mockServerStream) Context() context.Context {
	return m.ctx
}

func (m *mockServerStream) SendMsg(any) error {
	return nil
}

func (m *mockServerStream) RecvMsg(any) error {
	return nil
}

func TestStreamUsers(t *testing.T) {
	db := setupTestDB(t)
	handler := NewHandler(db)

	users := []User{
		{Name: "Ali", Email: "ali@example.com", Age: 25},
		{Name: "Sara", Email: "sara@example.com", Age: 24},
		{Name: "Reza", Email: "reza@example.com", Age: 28},
	}
	require.NoError(t, db.Create(&users).Error)

	stream := &mockServerStream{
		ctx: context.Background(),
	}

	err := handler.StreamUsers(&userpb.Empty{}, stream)

	require.NoError(t, err)
	require.Len(t, stream.users, 3)

	require.Equal(t, "Ali", stream.users[0].Name)
	require.Equal(t, "Sara", stream.users[1].Name)
	require.Equal(t, "Reza", stream.users[2].Name)
}

type mockClientStream struct {
	ctx      context.Context
	requests []*userpb.CreateUserRequest
	index    int
	response *userpb.CreateUsersResponse
}

func (m *mockClientStream) Recv() (*userpb.CreateUserRequest, error) {
	if m.index >= len(m.requests) {
		return nil, io.EOF
	}

	req := m.requests[m.index]
	m.index++

	return req, nil
}

func (m *mockClientStream) SendAndClose(res *userpb.CreateUsersResponse) error {
	m.response = res
	return nil
}

func (m *mockClientStream) SetHeader(metadata.MD) error {
	return nil
}

func (m *mockClientStream) SendHeader(metadata.MD) error {
	return nil
}

func (m *mockClientStream) SetTrailer(metadata.MD) {}

func (m *mockClientStream) Context() context.Context {
	return m.ctx
}

func (m *mockClientStream) SendMsg(any) error {
	return nil
}

func (m *mockClientStream) RecvMsg(any) error {
	return nil
}

func (m *mockClientStream) Header() (metadata.MD, error) {
	return nil, nil
}

func (m *mockClientStream) Trailer() metadata.MD {
	return nil
}

func (m *mockClientStream) CloseSend() error {
	return nil
}

func TestCreateUsers(t *testing.T) {
	db := setupTestDB(t)
	handler := NewHandler(db)

	t.Run("success", func(t *testing.T) {
		stream := &mockClientStream{
			ctx: context.Background(),
			requests: []*userpb.CreateUserRequest{
				{Name: "Ali", Email: "ali@example.com", Age: 25},
				{Name: "Sara", Email: "sara@example.com", Age: 24},
				{Name: "Reza", Email: "reza@example.com", Age: 28},
			},
		}

		err := handler.CreateUsers(stream)

		require.NoError(t, err)
		require.NotNil(t, stream.response)
		require.Equal(t, uint32(3), stream.response.CreatedCount)

		var count int64
		require.NoError(t, db.Model(&User{}).Count(&count).Error)
		require.Equal(t, int64(3), count)
	})

	t.Run("empty stream", func(t *testing.T) {
		stream := &mockClientStream{
			ctx: context.Background(),
		}

		err := handler.CreateUsers(stream)

		require.NoError(t, err)
		require.NotNil(t, stream.response)
		require.Equal(t, uint32(0), stream.response.CreatedCount)
	})

	t.Run("duplicate email", func(t *testing.T) {
		stream := &mockClientStream{
			ctx: context.Background(),
			requests: []*userpb.CreateUserRequest{
				{Name: "Ali", Email: "duplicate@example.com", Age: 25},
				{Name: "Sara", Email: "duplicate@example.com", Age: 24},
			},
		}

		err := handler.CreateUsers(stream)

		require.Error(t, err)
		require.Equal(t, codes.Internal, status.Code(err))
	})
}
