package suite

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"

	"flintsoftware.vn/flint-nhan-su/internal/access"
	"flintsoftware.vn/flint-nhan-su/internal/platform/config"
	"flintsoftware.vn/flint-nhan-su/internal/platform/database"
	"flintsoftware.vn/flint-nhan-su/internal/platform/router"
)

// A product with accounts, asked as its people. Each test works in a shop of its own.

type M = map[string]any
type L = []any

type shop struct {
	*testing.T
	*Suite
	ids                 map[string]string
	events              []access.Event
	key                 string
	approver, approvePw string
}

func openProduct(t *testing.T, product string, db *database.DB, over M, seed []byte) *Suite {
	t.Helper()
	raw, err := os.ReadFile("../../configs/" + product + "/config.json")
	if err != nil {
		t.Fatal(err)
	}
	var file M
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	delete(file, "walkInCustomer")
	for k, v := range over {
		file[k] = v
	}
	if raw, err = json.Marshal(file); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Demo.Enabled = seed != nil
	s, err := New(context.Background(), db, cfg, raw, seed)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func memory(t *testing.T) *database.DB {
	t.Helper()
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// people opens an account for each of them.
func (s *shop) people(people [][2]string) {
	s.Helper()
	s.Guard.Notify = func(e access.Event) { s.events = append(s.events, e) }
	for _, u := range people {
		name := u[0] + "1"
		id, err := s.Access.SaveUser(context.Background(), "", access.UserInput{Username: &name, Name: &u[0], Role: &u[1], Password: "matkhau-" + name}, nil)
		if err != nil {
			s.Fatal(err)
		}
		s.ids[u[0]] = id
	}
}

func (s *shop) ask(who, method, target string, body M) (int, any) {
	s.Helper()
	u, err := url.Parse(target)
	if err != nil {
		s.Fatal(err)
	}
	if s.approver != "" {
		body["approve"] = M{"username": s.approver, "password": s.approvePw}
	}
	raw, _ := json.Marshal(body)
	p, err := s.Access.Find(context.Background(), s.ids[who])
	if err != nil {
		s.Fatal(err)
	}
	r := s.Answer(context.Background(), &router.Request{Method: method, Path: u.Path, Query: u.Query(), Body: raw, Key: s.key}, p)
	s.key, s.approver, s.approvePw = "", "", ""
	if text, isText := r.Body.(string); isText {
		return r.Status, text
	}
	raw, _ = json.Marshal(r.Body)
	var out any
	json.Unmarshal(raw, &out)
	return r.Status, out
}

func (s *shop) ok(who, method, target string, body M) M {
	s.Helper()
	status, out := s.ask(who, method, target, body)
	if status >= 300 {
		s.Fatalf("%s %s %s: %d %v", who, method, target, status, out)
	}
	m, _ := out.(M)
	return m
}

func (s *shop) list(who, target string) L {
	s.Helper()
	status, out := s.ask(who, "GET", target, nil)
	if status != 200 {
		s.Fatalf("%s %s: %d %v", who, target, status, out)
	}
	if m, isPage := out.(M); isPage {
		return m["rows"].(L)
	}
	return out.(L)
}

// no expects a refusal. need is the right a manager could lend, or the words to look for.
func (s *shop) no(status int, need, who, method, target string, body M) {
	s.Helper()
	got, out := s.ask(who, method, target, body)
	raw, _ := json.Marshal(out)
	if got != status || !strings.Contains(string(raw), need) {
		s.Fatalf("%s %s %s: want %d %s, got %d %s", who, method, target, status, need, got, raw)
	}
}

func (s *shop) approve(username, password string) *shop {
	s.approver, s.approvePw = username, password
	return s
}

func (s *shop) same(what string, got, want any) {
	s.Helper()
	for _, v := range []*any{&got, &want} { // JSON has only one kind of number
		if n, ok := (*v).(int); ok {
			*v = float64(n)
		}
	}
	if !reflect.DeepEqual(got, want) {
		s.Fatalf("%s: want %v, got %v", what, want, got)
	}
}

func marshal(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func with(m, over M) M {
	for k, v := range over {
		m[k] = v
	}
	return m
}
