package services

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func kilocodeTestService(t *testing.T, profileStatus, balanceStatus int) *KilocodeService {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/profile", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("profile Authorization = %q, want Bearer test-token", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(profileStatus)
		if profileStatus == http.StatusOK {
			fmt.Fprint(w, `{"user":{"name":"Test User","email":"test@example.com"},"organizations":[]}`)
		} else {
			fmt.Fprint(w, `{"error":"unauthorized"}`)
		}
	})
	mux.HandleFunc("/api/profile/balance", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("balance Authorization = %q, want Bearer test-token", got)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(balanceStatus)
		if balanceStatus == http.StatusOK {
			fmt.Fprint(w, `{"balance":12.5}`)
		} else {
			fmt.Fprint(w, `{"error":"unauthorized"}`)
		}
	})

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return &KilocodeService{
		client:  srv.Client(),
		apiKey:  "test-token",
		apiBase: srv.URL,
	}
}

func TestKilocodeFetchProfileAndBalance(t *testing.T) {
	svc := kilocodeTestService(t, http.StatusOK, http.StatusOK)

	data, err := svc.fetch()
	if err != nil {
		t.Fatalf("fetch() error = %v, want nil", err)
	}
	if !data.Configured {
		t.Error("Configured = false, want true")
	}
	if data.Name != "Test User" || data.Email != "test@example.com" {
		t.Errorf("profile = %q/%q, want Test User/test@example.com", data.Name, data.Email)
	}
	if data.BalanceUSD != 12.5 {
		t.Errorf("BalanceUSD = %v, want 12.5", data.BalanceUSD)
	}
}

// Personal access tokens may be rejected by the profile endpoint while
// still being accepted for balance reads; the panel should then show
// the balance instead of going dark.
func TestKilocodeFetchProfileRejectedBalanceOK(t *testing.T) {
	svc := kilocodeTestService(t, http.StatusForbidden, http.StatusOK)

	data, err := svc.fetch()
	if err != nil {
		t.Fatalf("fetch() error = %v, want nil (balance fallback)", err)
	}
	if !data.Configured {
		t.Error("Configured = false, want true via balance fallback")
	}
	if data.BalanceUSD != 12.5 {
		t.Errorf("BalanceUSD = %v, want 12.5", data.BalanceUSD)
	}
	if data.Name != "" || data.Email != "" {
		t.Errorf("profile fields = %q/%q, want empty on fallback", data.Name, data.Email)
	}
}

func TestKilocodeFetchBothRejected(t *testing.T) {
	svc := kilocodeTestService(t, http.StatusUnauthorized, http.StatusUnauthorized)

	data, err := svc.fetch()
	if err == nil {
		t.Fatal("fetch() error = nil, want error when both endpoints reject")
	}
	if data != nil {
		t.Errorf("fetch() data = %+v, want nil", data)
	}
}

func TestKilocodeFetchBalanceFailsProfileOK(t *testing.T) {
	svc := kilocodeTestService(t, http.StatusOK, http.StatusInternalServerError)

	data, err := svc.fetch()
	if err != nil {
		t.Fatalf("fetch() error = %v, want nil", err)
	}
	if !data.Configured {
		t.Error("Configured = false, want true")
	}
	if data.BalanceUSD != 0 {
		t.Errorf("BalanceUSD = %v, want 0 when balance endpoint fails", data.BalanceUSD)
	}
	if data.Name != "Test User" {
		t.Errorf("Name = %q, want Test User", data.Name)
	}
}
