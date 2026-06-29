package grpc

import (
	"context"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	pb "github.com/vidhidoshi/distributed-url-shortener/api/proto/v1"
	"github.com/vidhidoshi/distributed-url-shortener/internal/domain"
	"github.com/vidhidoshi/distributed-url-shortener/internal/usecase"
)

const bufSize = 1024 * 1024

var lis *bufconn.Listener

func initGRPCServer(t *testing.T, repo domain.URLRepository, cache domain.CacheRepository) pb.URLShortenerServiceClient {
	lis = bufconn.Listen(bufSize)
	s := grpc.NewServer()

	shortener := usecase.NewShortenerUseCase(repo, cache)
	h := NewHandler(shortener, "http://localhost/")
	pb.RegisterURLShortenerServiceServer(s, h)

	go func() {
		if err := s.Serve(lis); err != nil && err.Error() != "closed" {
			t.Errorf("Server exited with error: %v", err)
		}
	}()

	conn, err := grpc.NewClient("passthrough://localhost/bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("Failed to dial bufnet: %v", err)
	}

	return pb.NewURLShortenerServiceClient(conn)
}

func TestGRPCHandler_ShortenAndResolve(t *testing.T) {
	repo := domain.NewMockURLRepository()
	cache := domain.NewMockCacheRepository()
	client := initGRPCServer(t, repo, cache)
	defer lis.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// 1. Test Shorten
	shortenResp, err := client.Shorten(ctx, &pb.ShortenRequest{
		LongUrl:     "https://github.com",
		CustomAlias: "git",
	})
	if err != nil {
		t.Fatalf("Shorten call failed: %v", err)
	}

	if shortenResp.ShortKey != "git" {
		t.Errorf("expected key 'git', got '%s'", shortenResp.ShortKey)
	}

	// 2. Test Resolve
	resolveResp, err := client.Resolve(ctx, &pb.ResolveRequest{
		ShortKey: "git",
	})
	if err != nil {
		t.Fatalf("Resolve call failed: %v", err)
	}

	if resolveResp.LongUrl != "https://github.com" {
		t.Errorf("expected long url 'https://github.com', got '%s'", resolveResp.LongUrl)
	}

	// 3. Test Resolve Not Found
	_, err = client.Resolve(ctx, &pb.ResolveRequest{
		ShortKey: "unknown",
	})
	if err == nil {
		t.Fatalf("expected error for unknown key, got nil")
	}
	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.NotFound {
		t.Errorf("expected status code NotFound, got %v", st.Code())
	}
}
