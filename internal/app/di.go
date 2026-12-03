package app

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/markgredasov/viewcode-problems/internal/app/closer"
	"github.com/markgredasov/viewcode-problems/internal/client/sandbox"
	sandboxcfg "github.com/markgredasov/viewcode-problems/internal/client/sandbox/config"
	submissionsclient "github.com/markgredasov/viewcode-problems/internal/client/submissions"
	problemhandler "github.com/markgredasov/viewcode-problems/internal/handler/problems"
	verificationhandler "github.com/markgredasov/viewcode-problems/internal/handler/verifications"
	dbpostgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
	"github.com/markgredasov/viewcode-problems/internal/platform/logger"
	problemsrepo "github.com/markgredasov/viewcode-problems/internal/repository/problems"
	verificationrepo "github.com/markgredasov/viewcode-problems/internal/repository/verifications"
	httpserver "github.com/markgredasov/viewcode-problems/internal/server/http/server"
	problemservice "github.com/markgredasov/viewcode-problems/internal/service/problems"
	verificationservice "github.com/markgredasov/viewcode-problems/internal/service/verifications"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/credentials/insecure"
)

type diContainer struct {
	log *logger.Logger

	poolOnce      func() (*dbpostgres.Pool, error)
	txManagerOnce func() (*dbpostgres.TxManager, error)

	sandboxAdapterOnce     func() (*sandbox.Adapter, error)
	submissionsAdapterOnce func() (*submissionsclient.Adapter, error)

	verificationsRepoOnce    func() (*verificationrepo.CodeVerificationRepository, error)
	verificationsServiceOnce func() (*verificationservice.VerificationsService, error)
	verificationsHandlerOnce func() (*verificationhandler.VerificationsHTTPHandler, error)
	problemsRepoOnce         func() (*problemsrepo.Repository, error)
	problemsServiceOnce      func() (*problemservice.ProblemsService, error)
	problemsHandlerOnce      func() (*problemhandler.ProblemsHTTPHandler, error)
}

func newDIContainer(ctx context.Context, log *logger.Logger) *diContainer {
	d := &diContainer{log: log}

	d.poolOnce = sync.OnceValues(func() (*dbpostgres.Pool, error) { return d.initPool(ctx) })
	d.txManagerOnce = sync.OnceValues(d.initTxManager)
	d.sandboxAdapterOnce = sync.OnceValues(d.initSandboxAdapter)
	d.submissionsAdapterOnce = sync.OnceValues(d.initSubmissionsAdapter)
	d.verificationsRepoOnce = sync.OnceValues(d.initVerificationsRepo)
	d.verificationsServiceOnce = sync.OnceValues(d.initVerificationsService)
	d.verificationsHandlerOnce = sync.OnceValues(d.initVerificationsHandler)
	d.problemsRepoOnce = sync.OnceValues(d.initProblemsRepo)
	d.problemsServiceOnce = sync.OnceValues(d.initProblemsService)
	d.problemsHandlerOnce = sync.OnceValues(d.initProblemsHandler)

	return d
}

func (d *diContainer) Logger() *logger.Logger {
	return d.log
}

func (d *diContainer) Pool() (*dbpostgres.Pool, error) {
	return d.poolOnce()
}

func (d *diContainer) TxManager() (*dbpostgres.TxManager, error) {
	return d.txManagerOnce()
}

func (d *diContainer) SandboxAdapter() (*sandbox.Adapter, error) {
	return d.sandboxAdapterOnce()
}

func (d *diContainer) SubmissionsAdapter() (*submissionsclient.Adapter, error) {
	return d.submissionsAdapterOnce()
}

func (d *diContainer) VerificationsRepo() (*verificationrepo.CodeVerificationRepository, error) {
	return d.verificationsRepoOnce()
}

func (d *diContainer) VerificationsService() (*verificationservice.VerificationsService, error) {
	return d.verificationsServiceOnce()
}

func (d *diContainer) VerificationsHandler() (*verificationhandler.VerificationsHTTPHandler, error) {
	return d.verificationsHandlerOnce()
}

func (d *diContainer) ProblemsRepo() (*problemsrepo.Repository, error) {
	return d.problemsRepoOnce()
}

func (d *diContainer) ProblemsService() (*problemservice.ProblemsService, error) {
	return d.problemsServiceOnce()
}

func (d *diContainer) ProblemsHandler() (*problemhandler.ProblemsHTTPHandler, error) {
	return d.problemsHandlerOnce()
}

func (d *diContainer) Routes() ([]httpserver.Route, error) {
	if err := d.Warmup(); err != nil {
		return nil, err
	}

	problemsHandler, err := d.ProblemsHandler()
	if err != nil {
		return nil, err
	}

	verificationsHandler, err := d.VerificationsHandler()
	if err != nil {
		return nil, err
	}

	var routes []httpserver.Route
	for _, getRoutes := range []func() []httpserver.Route{
		problemsHandler.Routes,
		verificationsHandler.Routes,
	} {
		routes = append(routes, getRoutes()...)
	}
	return routes, nil
}

func (d *diContainer) initPool(ctx context.Context) (*dbpostgres.Pool, error) {
	log := d.Logger()

	cfg := dbpostgres.NewConfigMust()
	pool, err := dbpostgres.NewConnectionPool(ctx, cfg)
	if err != nil {
		log.Error("initialize pool", logger.Err(err))
		return nil, fmt.Errorf("init pool: %w", err)
	}

	closer.Add("connection pool", func(_ context.Context) error {
		pool.Close()
		return nil
	})

	return pool, nil
}

func (d *diContainer) initTxManager() (*dbpostgres.TxManager, error) {
	pool, err := d.Pool()
	if err != nil {
		return nil, fmt.Errorf("init tx manager: %w", err)
	}

	return dbpostgres.NewTxManager(pool), nil
}

func (d *diContainer) initSandboxAdapter() (*sandbox.Adapter, error) {
	cfg, err := sandboxcfg.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("init sandbox adapter config: %w", err)
	}

	adapter, err := sandbox.NewAdapter(cfg)
	if err != nil {
		return nil, fmt.Errorf("init sandbox adapter: %w", err)
	}

	return adapter, nil
}

func (d *diContainer) initSubmissionsAdapter() (*submissionsclient.Adapter, error) {
	cfg, err := submissionsclient.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("init submissions adapter config: %w", err)
	}

	adapter, err := submissionsclient.NewAdapter(cfg,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithConnectParams(grpc.ConnectParams{
			Backoff: backoff.Config{
				BaseDelay:  200 * time.Millisecond,
				Multiplier: 1.6,
				Jitter:     0.2,
				MaxDelay:   5 * time.Second,
			},
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("create submissions adapter (addr=%s): %w", cfg.Address, err)
	}

	closer.Add("submissions adapter", func(_ context.Context) error {
		return adapter.Close()
	})

	return adapter, nil
}

func (d *diContainer) initVerificationsRepo() (*verificationrepo.CodeVerificationRepository, error) {
	pool, err := d.Pool()
	if err != nil {
		return nil, fmt.Errorf("init verifications repo: %w", err)
	}
	return verificationrepo.New(pool), nil
}

func (d *diContainer) initVerificationsService() (*verificationservice.VerificationsService, error) {
	repo, err := d.VerificationsRepo()
	if err != nil {
		return nil, fmt.Errorf("init verifications service: %w", err)
	}

	return verificationservice.New(repo), nil
}

func (d *diContainer) initVerificationsHandler() (*verificationhandler.VerificationsHTTPHandler, error) {
	service, err := d.VerificationsService()
	if err != nil {
		return nil, fmt.Errorf("init verifications handler: %w", err)
	}
	return verificationhandler.New(service), nil
}

func (d *diContainer) initProblemsRepo() (*problemsrepo.Repository, error) {
	pool, err := d.Pool()
	if err != nil {
		return nil, fmt.Errorf("init problems repo: %w", err)
	}

	return problemsrepo.New(pool), nil
}

func (d *diContainer) initProblemsService() (*problemservice.ProblemsService, error) {
	repo, err := d.ProblemsRepo()
	if err != nil {
		return nil, fmt.Errorf("init problems service: %w", err)
	}

	return problemservice.New(repo), nil
}

func (d *diContainer) initProblemsHandler() (*problemhandler.ProblemsHTTPHandler, error) {
	service, err := d.ProblemsService()
	if err != nil {
		return nil, fmt.Errorf("init problems handler: %w", err)
	}

	return problemhandler.New(service), nil
}

func (d *diContainer) Warmup() error {
	var errs []error

	if _, err := d.TxManager(); err != nil {
		errs = append(errs, fmt.Errorf("tx manager: %w", err))
	}
	if _, err := d.SandboxAdapter(); err != nil {
		errs = append(errs, fmt.Errorf("sandbox adapter: %w", err))
	}
	if _, err := d.SubmissionsAdapter(); err != nil {
		errs = append(errs, fmt.Errorf("submissions adapter: %w", err))
	}
	if _, err := d.VerificationsHandler(); err != nil {
		errs = append(errs, fmt.Errorf("verifications handler: %w", err))
	}
	if _, err := d.ProblemsHandler(); err != nil {
		errs = append(errs, fmt.Errorf("problems handler: %w", err))
	}

	return errors.Join(errs...)
}
