package grpc

import (
	"context"
	"errors"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/vidhidoshi/distributed-url-shortener/api/proto/v1"
	"github.com/vidhidoshi/distributed-url-shortener/internal/domain"
	"github.com/vidhidoshi/distributed-url-shortener/internal/usecase"
)

// Handler implements the gRPC server service interface.
type Handler struct {
	pb.UnimplementedURLShortenerServiceServer
	shortener *usecase.ShortenerUseCase
	baseURL   string
}

// NewHandler returns a new gRPC server handler instance.
func NewHandler(shortener *usecase.ShortenerUseCase, baseURL string) *Handler {
	return &Handler{
		shortener: shortener,
		baseURL:   baseURL,
	}
}

// Shorten receives long URLs and returns generated keys via gRPC.
func (h *Handler) Shorten(ctx context.Context, req *pb.ShortenRequest) (*pb.ShortenResponse, error) {
	var expiresAt *time.Time
	if req.ExpiresAt != nil {
		t := req.ExpiresAt.AsTime()
		expiresAt = &t
	}

	urlObj, err := h.shortener.Shorten(ctx, req.LongUrl, req.CustomAlias, expiresAt)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidURL) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		if errors.Is(err, domain.ErrAliasConflict) {
			return nil, status.Error(codes.AlreadyExists, err.Error())
		}
		return nil, status.Error(codes.Internal, "failed to shorten URL")
	}

	var pbExpires *timestamppb.Timestamp
	if urlObj.ExpiresAt != nil {
		pbExpires = timestamppb.New(*urlObj.ExpiresAt)
	}

	return &pb.ShortenResponse{
		ShortUrl:  h.baseURL + urlObj.ShortKey,
		ShortKey:  urlObj.ShortKey,
		ExpiresAt: pbExpires,
	}, nil
}

// Resolve processes URL keys and redirects them via gRPC response payload.
func (h *Handler) Resolve(ctx context.Context, req *pb.ResolveRequest) (*pb.ResolveResponse, error) {
	if req.ShortKey == "" {
		return nil, status.Error(codes.InvalidArgument, "missing short key")
	}

	urlObj, err := h.shortener.Resolve(ctx, req.ShortKey)
	if err != nil {
		if errors.Is(err, domain.ErrURLNotFound) {
			return nil, status.Error(codes.NotFound, "URL not found")
		}
		if errors.Is(err, domain.ErrURLExpired) {
			return nil, status.Error(codes.DeadlineExceeded, "URL has expired")
		}
		return nil, status.Error(codes.Internal, "failed to resolve URL")
	}

	return &pb.ResolveResponse{
		LongUrl: urlObj.LongURL,
	}, nil
}
