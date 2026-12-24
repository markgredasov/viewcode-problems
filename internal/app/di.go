package app

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/markgredasov/viewcode-platform/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/markgredasov/viewcode-problems/internal/app/closer"
	submissionsclient "github.com/markgredasov/viewcode-problems/internal/client/submissions"
	problemadminhandler "github.com/markgredasov/viewcode-problems/internal/handler/admin"
	problemuserhandler "github.com/markgredasov/viewcode-problems/internal/handler/user"
	"github.com/markgredasov/viewcode-problems/internal/platform/clock"
	dbpostgres "github.com/markgredasov/viewcode-problems/internal/platform/database/postgres"
	uuidgenerator "github.com/markgredasov/viewcode-problems/internal/platform/uuid"
	problemlanguagesrepo "github.com/markgredasov/viewcode-problems/internal/repository/problem_languages"
	problemsrepo "github.com/markgredasov/viewcode-problems/internal/repository/problems"
	problemservice "github.com/markgredasov/viewcode-problems/internal/service/problems"
)

type diContainer struct {
	log *logger.Logger

	poolOnce      func() (*dbpostgres.Pool, error)
	txManagerOnce func() (*dbpostgres.TxManager, error)

	clockOnce       func() *clock.Clock
	idGeneratorOnce func() *uuidgenerator.UuidGenerator

	submissionsAdapterOnce func() (*submissionsclient.Adapter, error)

	problemsRepoOnce         func() (*problemsrepo.Repository, error)
	problemLanguagesRepoOnce func() (*problemlanguagesrepo.Repository, error)
	problemsServiceOnce      func() (*problemservice.Service, error)
	userHadnlerOnce          func() (*problemuserhandler.Handler, error)
	adminHandlerOnce         func() (*problemadminhandler.Handler, error)
}

func newDIContainer(ctx context.Context, log *logger.Logger) *diContainer {
	d := &diContainer{log: log}

	d.poolOnce = sync.OnceValues(func() (*dbpostgres.Pool, error) { return d.initPool(ctx) })
	d.txManagerOnce = sync.OnceValues(d.initTxManager)

	d.clockOnce = sync.OnceValue(d.initClock)
	d.idGeneratorOnce = sync.OnceValue(d.initUuidGenerator)

	d.submissionsAdapterOnce = sync.OnceValues(d.initSubmissionsAdapter)
	d.problemsRepoOnce = sync.OnceValues(d.initProblemsRepo)
	d.problemLanguagesRepoOnce = sync.OnceValues(d.initProblemLanguagesRepo)
	d.problemsServiceOnce = sync.OnceValues(d.initProblemsService)
	d.userHadnlerOnce = sync.OnceValues(d.initUserHandler)
	d.adminHandlerOnce = sync.OnceValues(d.initAdminHandler)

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

func (d *diContainer) Clock() *clock.Clock {
	return d.clockOnce()
}

func (d *diContainer) IdGenerator() *uuidgenerator.UuidGenerator {
	return d.idGeneratorOnce()
}

func (d *diContainer) SubmissionsAdapter() (*submissionsclient.Adapter, error) {
	return d.submissionsAdapterOnce()
}

func (d *diContainer) ProblemsRepo() (*problemsrepo.Repository, error) {
	return d.problemsRepoOnce()
}

func (d *diContainer) ProblemLanguagesRepo() (*problemlanguagesrepo.Repository, error) {
	return d.problemLanguagesRepoOnce()
}

func (d *diContainer) ProblemsService() (*problemservice.Service, error) {
	return d.problemsServiceOnce()
}

func (d *diContainer) UserHandler() (*problemuserhandler.Handler, error) {
	return d.userHadnlerOnce()
}

func (d *diContainer) AdminHandler() (*problemadminhandler.Handler, error) {
	return d.adminHandlerOnce()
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

func (d *diContainer) initClock() *clock.Clock {
	return clock.New()
}

func (d *diContainer) initUuidGenerator() *uuidgenerator.UuidGenerator {
	return uuidgenerator.New()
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

func (d *diContainer) initProblemsRepo() (*problemsrepo.Repository, error) {
	pool, err := d.Pool()
	if err != nil {
		return nil, fmt.Errorf("init problems repo: %w", err)
	}

	return problemsrepo.New(pool), nil
}

func (d *diContainer) initProblemLanguagesRepo() (*problemlanguagesrepo.Repository, error) {
	pool, err := d.Pool()
	if err != nil {
		return nil, fmt.Errorf("init problem languages repo: %w", err)
	}

	return problemlanguagesrepo.New(pool), nil
}

func (d *diContainer) initProblemsService() (*problemservice.Service, error) {
	problemsRepo, err := d.ProblemsRepo()
	if err != nil {
		return nil, fmt.Errorf("init problems service: %w", err)
	}

	problemLanguagesRepo, err := d.ProblemLanguagesRepo()
	if err != nil {
		return nil, fmt.Errorf("init problems service: %w", err)
	}

	return problemservice.New(problemsRepo, problemLanguagesRepo, d.Clock(), d.IdGenerator()), nil
}

func (d *diContainer) initUserHandler() (*problemuserhandler.Handler, error) {
	service, err := d.ProblemsService()
	if err != nil {
		return nil, fmt.Errorf("init problems user handler: %w", err)
	}

	return problemuserhandler.New(service), nil
}

func (d *diContainer) initAdminHandler() (*problemadminhandler.Handler, error) {
	service, err := d.ProblemsService()
	if err != nil {
		return nil, fmt.Errorf("init admin problems handler: %w", err)
	}

	return problemadminhandler.New(service), nil
}

func (d *diContainer) Warmup() error {
	var errs []error

	if _, err := d.TxManager(); err != nil {
		errs = append(errs, fmt.Errorf("tx manager: %w", err))
	}
	if _, err := d.SubmissionsAdapter(); err != nil {
		errs = append(errs, fmt.Errorf("submissions adapter: %w", err))
	}
	if _, err := d.UserHandler(); err != nil {
		errs = append(errs, fmt.Errorf("problems user handler: %w", err))
	}
	if _, err := d.AdminHandler(); err != nil {
		errs = append(errs, fmt.Errorf("problems admin handler: %w", err))
	}

	return errors.Join(errs...)
}
