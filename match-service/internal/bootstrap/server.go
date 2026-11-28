package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"

	"quiz-arena/match-service/config"
	"quiz-arena/match-service/internal/api/match_service_api"
	"quiz-arena/match-service/internal/pb/match_api"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func AppRun(cfg *config.Config, api *match_service_api.MatchServiceAPI) {
	go func() {
		if err := runGRPCServer(cfg.Server.GRPCPort, api); err != nil {
			panic(fmt.Errorf("failed to run gRPC server: %v", err))
		}
	}()
	if err := runGatewayServer(cfg); err != nil {
		panic(fmt.Errorf("failed to run gateway server: %v", err))
	}
}

func runGRPCServer(port int, api *match_service_api.MatchServiceAPI) error {
	addr := fmt.Sprintf(":%d", port)
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	s := grpc.NewServer()
	match_api.RegisterMatchServiceServer(s, api)
	slog.Info("match gRPC server listening", "addr", addr)
	return s.Serve(lis)
}

func runGatewayServer(cfg *config.Config) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	swaggerPath := os.Getenv("SWAGGER_PATH")
	if swaggerPath == "" {
		swaggerPath = "internal/pb/swagger/match_api/match.swagger.json"
	}
	if _, err := os.Stat(swaggerPath); os.IsNotExist(err) {
		panic(fmt.Errorf("swagger file not found: %s", swaggerPath))
	}
	r := chi.NewRouter()
	r.Get("/swagger.json", func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, swaggerPath)
	})
	r.Get("/docs/*", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	grpcAddr := fmt.Sprintf("localhost:%d", cfg.Server.GRPCPort)
	err := match_api.RegisterMatchServiceHandlerFromEndpoint(ctx, mux, grpcAddr, opts)
	if err != nil {
		panic(err)
	}
	r.Mount("/", mux)
	httpAddr := fmt.Sprintf(":%d", cfg.Server.HTTPPort)
	slog.Info("match gRPC-Gateway listening", "addr", httpAddr)
	return http.ListenAndServe(httpAddr, r)
}