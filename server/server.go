package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "github.com/Thumbi-eng/grpc-todo-backend/pb"

	"github.com/google/uuid"
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedTodoServiceServer
	todos []*pb.Todo
}

func (s *server) CreateTodo(ctx context.Context, req *pb.CreateTodoRequest) (*pb.CreateTodoResponse, error) {
	todo := &pb.Todo{
		Id:        uuid.New().String(),
		Title:     req.Title,
		Completed: false,
	}
	s.todos = append(s.todos, todo)
	return &pb.CreateTodoResponse{Todo: todo}, nil
}

func (s *server) ListTodos(ctx context.Context, req *pb.ListTodosRequest) (*pb.ListTodosResponse, error) {
	return &pb.ListTodosResponse{Todos: s.todos}, nil
}

func (s *server) UpdateTodo(ctx context.Context, req *pb.UpdateTodoRequest) (*pb.UpdateTodoResponse, error) {
	for _, t := range s.todos {
		if t.Id == req.Id {
			t.Completed = req.Completed
			return &pb.UpdateTodoResponse{Todo: t}, nil
		}
	}
	return nil, fmt.Errorf("todo not found")
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterTodoServiceServer(s, &server{})
	log.Println("gRPC server running on :50051")
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
