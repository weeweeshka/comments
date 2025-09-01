package transport

import (
	"context"
	"github.com/weeweeshka/comments/internal/domain/models"
	pb "github.com/weeweeshka/comments_proto/gen/go/comments"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Comments interface {
	CreateComment(ctx context.Context, filmID int32, title string, content string) (int32, error)
	GetComments(ctx context.Context, filmID int32) ([]models.Comment, error)
	DeleteComment(ctx context.Context, commentID int32) (bool, error)
}

type serverApi struct {
	pb.UnimplementedCommentsServer
	api Comments
}

func RegisterServer(server *grpc.Server, api Comments) {
	pb.RegisterCommentsServer(server, &serverApi{api: api})
}

func (s *serverApi) CreateComment(ctx context.Context, req *pb.CreateCommentRequest) (*pb.CreateCommentResponse, error) {
	if req.GetFilmId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "FilmID is required")
	}

	if req.GetComment().GetTitle() == "" {
		return nil, status.Error(codes.InvalidArgument, "Title is required")
	}

	if req.GetComment().GetContent() == "" {
		return nil, status.Error(codes.InvalidArgument, "Title is required")
	}

	commentID, err := s.api.CreateComment(ctx, req.GetFilmId(), req.GetComment().GetTitle(), req.GetComment().GetContent())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	return &pb.CreateCommentResponse{CommentId: commentID}, nil
}

func (s *serverApi) GetComments(ctx context.Context, req *pb.GetCommentsRequest) (*pb.GetCommentsResponse, error) {
	if req.GetFilmId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "FilmID is required")
	}

	comments, err := s.api.GetComments(ctx, req.GetFilmId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	pbComments := make([]*pb.Comment, 0, len(comments))
	for _, comment := range comments {
		pbComments = append(pbComments, &pb.Comment{
			Title:   comment.Title,
			Content: comment.Content,
		})
	}

	return &pb.GetCommentsResponse{Comments: pbComments}, nil
}

func (s *serverApi) DeleteComment(ctx context.Context, req *pb.DeleteCommentRequest) (*pb.DeleteCommentResponse, error) {
	if req.GetFilmId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "FilmID is required")
	}

	success, err := s.api.DeleteComment(ctx, req.GetFilmId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &pb.DeleteCommentResponse{Success: success}, nil
}
