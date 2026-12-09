package app

import (
	"context"
	"fmt"
	"time"

	"github.com/markgredasov/viewcode-platform/logger"
	"github.com/markgredasov/viewcode-platform/server/grpc/interceptor"
	grpcserver "github.com/markgredasov/viewcode-platform/server/grpc/server"
	"google.golang.org/grpc"

	"github.com/markgredasov/viewcode-problems/internal/app/closer"
	problemsv1 "github.com/markgredasov/viewcode-problems/pkg/api/v1/problems"
)

type App struct {
	diContainer *diContainer
	server      *grpcserver.Server
}

func New(ctx context.Context, log *logger.Logger) (*App, error) {
	a := &App{
		diContainer: newDIContainer(ctx, log),
	}

	if err := a.diContainer.Warmup(); err != nil {
		return nil, fmt.Errorf("warmup: %w", err)
	}

	if err := a.initServer(); err != nil {
		return nil, fmt.Errorf("init deps: %w", err)
	}

	return a, nil
}

func (a *App) Run(ctx context.Context) error {
	log := a.diContainer.Logger()

	defer func() {
		closerCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()

		if err := closer.CloseAll(closerCtx, log); err != nil {
			log.Error("close deps", logger.Err(err))
		}
	}()

	ctx = logger.InCtx(ctx, log)

	if err := a.server.Run(ctx); err != nil {
		return err
	}

	return nil
}

func (a *App) initServer() error {
	cfg, err := grpcserver.NewConfig()
	if err != nil {
		return fmt.Errorf("grpc server config: %w", err)
	}

	opts := interceptor.Chain(
		interceptor.RequestID(),
		interceptor.Logging(a.diContainer.Logger()),
		interceptor.ErrorMapping(),
		interceptor.Recovery(),
	)

	opts = append(opts, grpc.ChainUnaryInterceptor(interceptor.Validate()))

	server := grpcserver.New(cfg, a.diContainer.Logger(), opts...)

	if err := a.registerServices(server.Registrar()); err != nil {
		return fmt.Errorf("register services: %w", err)
	}

	a.server = server

	return nil
}

func (a *App) registerServices(registrar grpc.ServiceRegistrar) error {
	user, err := a.diContainer.UserHandler()
	if err != nil {
		return fmt.Errorf("register user service: %w", err)
	}

	admin, err := a.diContainer.AdminHandler()
	if err != nil {
		return fmt.Errorf("register admin service: %w", err)
	}

	problemsv1.RegisterProblemServiceServer(registrar, user)
	problemsv1.RegisterProblemAdminServiceServer(registrar, admin)

	return nil
}
