// Package suite puts the domains together into one application. The web server, the browser demo and the tests
// all start here, so they run the same program.
package suite

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"flintsoftware.vn/flint-nhan-su/internal/access"
	"flintsoftware.vn/flint-nhan-su/internal/platform/config"
	"flintsoftware.vn/flint-nhan-su/internal/platform/database"
	"flintsoftware.vn/flint-nhan-su/internal/platform/events"
	"flintsoftware.vn/flint-nhan-su/internal/platform/numbering"
	"flintsoftware.vn/flint-nhan-su/internal/platform/router"
	"flintsoftware.vn/flint-nhan-su/internal/platform/session"
	"flintsoftware.vn/flint-nhan-su/internal/platform/settings"
)

type Suite struct {
	DB     *database.DB
	Config *config.Live
	Router *router.Router
	HR     *HR
	Access *access.Service
	Guard  *access.Guard

	settings *settings.Service
	bus      *events.Bus
	numbers  numbering.Numbering
	seed     []byte
	tables   []string // to empty before the sample data is loaded again
	domains  []string // whose tables this program keeps up to date
}

type part struct {
	domain string
	steps  []database.Migration
}

// New opens the application on a database, bringing its tables up to date. file is the text the configuration was
// read from. With a seed, an empty database is filled with sample data that visitors can load again.
func New(ctx context.Context, db *database.DB, cfg *config.Config, file, seed []byte) (*Suite, error) {
	s := &Suite{DB: db, Config: config.NewLive(cfg), Router: &router.Router{}, bus: events.NewBus(), numbers: numbering.Numbering{DB: db, Prefixes: cfg.Numbering}, seed: seed}
	if err := s.migrate(ctx, part{"auth", session.Migrations}, part{"numbering", numbering.Migrations}); err != nil {
		return nil, err
	}
	s.tables = []string{"counters"}
	if err := s.addHR(ctx, file); err != nil {
		return nil, err
	}
	if seed == nil {
		return s, nil
	}
	s.Router.Handle("POST /api/demo/reset", func(ctx context.Context, _ *router.Request) (router.Response, error) {
		return router.OK(router.Done, s.LoadDemo(ctx))
	})
	used, err := database.Exists(ctx, db, "SELECT 1 FROM hr_employees")
	if err == nil && !used {
		err = s.LoadDemo(ctx)
	}
	if err == nil {
		err = s.Access.DemoPeople(ctx)
	}
	return s, err
}

func (s *Suite) migrate(ctx context.Context, parts ...part) error {
	for _, p := range parts {
		if err := s.DB.Migrate(ctx, p.domain, p.steps); err != nil {
			return err
		}
		s.domains = append(s.domains, p.domain)
	}
	return nil
}

// Strange names the parts of the database that belong to a module which is not switched on here.
func (s *Suite) Strange(ctx context.Context) ([]string, error) {
	found, err := database.All[string](ctx, s.DB, "SELECT domain FROM schema_versions ORDER BY domain")
	return slices.DeleteFunc(found, func(d string) bool { return slices.Contains(s.domains, d) }), err
}

// Answer carries out a request. person is nil in products without accounts.
func (s *Suite) Answer(ctx context.Context, req *router.Request, person *config.Person) router.Response {
	if s.Guard != nil {
		return s.Guard.Serve(ctx, req, person)
	}
	return s.Router.Serve(ctx, req)
}

// LoadDemo throws everything away and loads the sample data through the same use cases a person goes through.
func (s *Suite) LoadDemo(ctx context.Context) (err error) {
	if s.seed == nil {
		return errors.New("no sample data")
	}
	var data seedData
	if err := json.Unmarshal(s.seed, &data); err != nil {
		return err
	}
	before := s.Config.Get()
	defer func() {
		if err != nil {
			s.Config.Set(before)
		}
	}()
	return s.DB.Tx(ctx, func(ctx context.Context) error {
		if _, err := s.DB.Exec(ctx, "PRAGMA defer_foreign_keys=ON"); err != nil { // checked at the end, so the order does not matter
			return err
		}
		for _, t := range s.tables {
			if _, err := s.DB.Exec(ctx, "DELETE FROM "+t); err != nil {
				return err
			}
		}
		if s.settings != nil { // the sample data is made with the settings of the file
			fresh, err := s.settings.Refresh(ctx)
			if err != nil {
				return err
			}
			s.Config.Set(fresh)
		}
		if err := s.Access.DemoPeople(ctx); err != nil {
			return err
		}
		return data.HR.load(ctx, s.HR)
	})
}
