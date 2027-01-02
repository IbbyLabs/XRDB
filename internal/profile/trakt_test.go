package profile

import (
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestATraktLinkIsSealedAndRoundTrips(t *testing.T) {
	s, path := storeWithKey(t)
	p := &Profile{ID: "linked", Type: "poster", Config: json.RawMessage(`{}`)}
	if err := s.Save(p); err != nil {
		t.Fatal(err)
	}
	want := &TraktAuth{AccessToken: "access-token-value", RefreshToken: "refresh-token-value", ExpiresAt: 1234}
	if err := s.SetTraktAuth(p.ID, want); err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var stored string
	if err := db.QueryRow(`SELECT trakt_auth FROM profiles WHERE id = ?`, p.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == "" || strings.Contains(stored, "access-token-value") || strings.Contains(stored, "refresh-token-value") {
		t.Fatalf("the stored link is readable: %q", stored)
	}

	got, err := s.TraktAuth(p.ID)
	if err != nil || got == nil || *got != *want {
		t.Fatalf("read back %+v, %v; want %+v", got, err, want)
	}
	if !got.Linked() {
		t.Error("a link with both tokens does not report linked")
	}
}

func TestAProfileEditKeepsTheTraktLink(t *testing.T) {
	s, _ := storeWithKey(t)
	p := &Profile{ID: "keeps", Type: "poster", Config: json.RawMessage(`{}`)}
	if err := s.Save(p); err != nil {
		t.Fatal(err)
	}
	if err := s.SetTraktAuth(p.ID, &TraktAuth{AccessToken: "a", RefreshToken: "r"}); err != nil {
		t.Fatal(err)
	}
	p.Config = json.RawMessage(`{"size":"large"}`)
	if err := s.Update(p); err != nil {
		t.Fatal(err)
	}
	got, err := s.TraktAuth(p.ID)
	if err != nil || !got.Linked() {
		t.Fatalf("after an edit the link is %+v, %v", got, err)
	}
}

func TestClearingATraktLinkLeavesNothing(t *testing.T) {
	s, _ := storeWithKey(t)
	p := &Profile{ID: "clears", Type: "poster", Config: json.RawMessage(`{}`)}
	if err := s.Save(p); err != nil {
		t.Fatal(err)
	}
	if err := s.SetTraktAuth(p.ID, &TraktAuth{AccessToken: "a", RefreshToken: "r"}); err != nil {
		t.Fatal(err)
	}
	if err := s.SetTraktAuth(p.ID, nil); err != nil {
		t.Fatal(err)
	}
	if got, err := s.TraktAuth(p.ID); err != nil || got != nil {
		t.Fatalf("a cleared link reads back as %+v, %v", got, err)
	}
	if err := s.SetTraktAuth("missing", &TraktAuth{AccessToken: "a"}); !errors.Is(err, ErrNotFound) {
		t.Errorf("linking a missing profile: %v, want ErrNotFound", err)
	}
}

func TestATraktLinkIsRefusedWithoutAnEncryptionKey(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "p.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	p := &Profile{ID: "nokey", Type: "poster", Config: json.RawMessage(`{}`)}
	if err := s.Save(p); err != nil {
		t.Fatal(err)
	}
	if err := s.SetTraktAuth(p.ID, &TraktAuth{AccessToken: "a", RefreshToken: "r"}); !errors.Is(err, ErrNoEncryptionKey) {
		t.Fatalf("got %v, want ErrNoEncryptionKey", err)
	}
}

func TestAChangeToATraktLinkStartsAgainFromANewerOne(t *testing.T) {
	s, _ := storeWithKey(t)
	changeStartsAgain(t, s)
}

func TestPostgresAChangeToATraktLinkStartsAgainFromANewerOne(t *testing.T) {
	s := postgresStore(t)
	keyed, _ := storeWithKey(t)
	s.aead = keyed.aead
	changeStartsAgain(t, s)
}

func changeStartsAgain(t *testing.T, s *Store) {
	t.Helper()
	if err := s.Save(&Profile{ID: "raced", Type: "poster", Config: json.RawMessage(`{}`)}); err != nil {
		t.Fatal(err)
	}
	link := func(refresh string) *TraktAuth { return &TraktAuth{AccessToken: "a", RefreshToken: refresh} }
	if err := s.SetTraktAuth("raced", link("old")); err != nil {
		t.Fatal(err)
	}
	var seen []string
	err := s.ChangeTraktAuth("raced", func(now *TraktAuth) (*TraktAuth, bool) {
		seen = append(seen, now.RefreshToken)
		if len(seen) == 1 {
			if err := s.SetTraktAuth("raced", link("newer")); err != nil {
				t.Fatal(err)
			}
		}
		return &TraktAuth{NeedsRelink: true}, now.RefreshToken == "old"
	})
	if err != nil || strings.Join(seen, " ") != "old newer" {
		t.Fatalf("saw %v, %v; want old then newer", seen, err)
	}
	if got, err := s.TraktAuth("raced"); err != nil || got.NeedsRelink || got.RefreshToken != "newer" {
		t.Errorf("stored %+v, %v; want the newer link untouched", got, err)
	}
	if err := s.ChangeTraktAuth("raced", func(now *TraktAuth) (*TraktAuth, bool) { return link(now.RefreshToken + "+1"), true }); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.TraktAuth("raced"); got.RefreshToken != "newer+1" {
		t.Errorf("an undisturbed change stored %+v", got)
	}
	n := 0
	err = s.ChangeTraktAuth("raced", func(*TraktAuth) (*TraktAuth, bool) {
		n++
		_ = s.SetTraktAuth("raced", link("busy"))
		return nil, true
	})
	if !errors.Is(err, errTraktLinkBusy) || n != traktChangeTries {
		t.Errorf("a link that never settled: %v after %d tries", err, n)
	}
	if err := s.ChangeTraktAuth("missing", func(*TraktAuth) (*TraktAuth, bool) { return link("x"), true }); !errors.Is(err, ErrNotFound) {
		t.Errorf("changing a missing profile: %v, want ErrNotFound", err)
	}
}
